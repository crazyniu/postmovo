package notifications

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/capabilities"
	"github.com/openpost/backend/internal/jobregistry"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/wording"
)

// PostMovo: every notification stored for a person also goes to their phones,
// in the phone's language and the app's words, and opens the page that helps.

// ErrPushDeviceGone means the app is no longer installed under this ID.
var ErrPushDeviceGone = errors.New("the push device is gone")

// Push channels, which Android shows as categories the person can turn off.
const (
	pushChannelUpdates   = "updates"
	pushChannelReminders = "reminders"
)

// PushMessage is one push to one phone.
type PushMessage struct {
	InstallationID string
	Title          string
	Body           string
	Channel        string
	Data           map[string]string
}

// PushPort sends a push. A dead installation answers ErrPushDeviceGone.
type PushPort interface {
	SendPush(context.Context, PushMessage) error
}

// PushDeviceInput is the phone of the signed-in session.
type PushDeviceInput struct {
	UserID, SessionID, InstallationID, Platform, Language, AppVersion string
}

type pushJob struct {
	NotificationID string `json:"notification_id"`
	DeviceID       string `json:"device_id"`
}

// PushAvailable reports whether this server can send pushes.
func (s *Service) PushAvailable() bool { return s != nil && s.push != nil }

// SavePushDevice stores the session's phone. A session has one phone and an
// installation one owner, so whoever signs in last on a phone gets its pushes.
func (s *Service) SavePushDevice(ctx context.Context, input PushDeviceInput) error {
	now := s.now()
	device := &models.PushDevice{
		ID: uuid.NewString(), UserID: input.UserID, SessionID: input.SessionID, InstallationID: input.InstallationID,
		Platform: input.Platform, Language: input.Language, AppVersion: input.AppVersion,
		CreatedAt: now, UpdatedAt: now,
	}
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewDelete().Model((*models.PushDevice)(nil)).
			Where("installation_id = ? AND session_id <> ?", input.InstallationID, input.SessionID).Exec(ctx); err != nil {
			return err
		}
		_, err := tx.NewInsert().Model(device).
			On("CONFLICT (session_id) DO UPDATE").
			Set("installation_id = EXCLUDED.installation_id").Set("platform = EXCLUDED.platform").
			Set("language = EXCLUDED.language").Set("app_version = EXCLUDED.app_version").
			Set("updated_at = EXCLUDED.updated_at").
			Exec(ctx)
		if err != nil {
			return err
		}
		// Mails to somebody who only uses the phone app take the phone's language.
		language := wording.Spoken(input.Language)
		if language == "" {
			return nil
		}
		_, err = tx.NewUpdate().Model((*models.User)(nil)).Set("language = ?", language).
			Where("id = ? AND language = ''", input.UserID).Exec(ctx)
		return err
	})
}

// RemovePushDevice stops the pushes of one session's phone.
func (s *Service) RemovePushDevice(ctx context.Context, sessionID string) error {
	_, err := s.db.NewDelete().Model((*models.PushDevice)(nil)).Where("session_id = ?", sessionID).Exec(ctx)
	return err
}

// enqueuePushes queues a stored notification for each of the person's phones,
// one job per phone so a retry never repeats it on another.
func (s *Service) enqueuePushes(ctx context.Context, db bun.IDB, note *models.UserNotification) error {
	if s.push == nil {
		return nil
	}
	muted, err := s.isMutedWithDB(ctx, db, note.UserID, note.WorkspaceID, true)
	if err != nil || muted {
		return err
	}
	var deviceIDs []string
	if err := db.NewSelect().Model((*models.PushDevice)(nil)).Column("id").
		Where("user_id = ?", note.UserID).Order("id ASC").Scan(ctx, &deviceIDs); err != nil {
		return err
	}
	for _, id := range deviceIDs {
		payload, err := json.Marshal(pushJob{NotificationID: note.ID, DeviceID: id})
		if err != nil {
			return err
		}
		if _, _, err := jobregistry.Enqueue(ctx, db, jobregistry.Spec{
			Type: jobregistry.TypePostmovoPush, Payload: string(payload), RunAt: s.now(),
		}); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) handlePush(ctx context.Context, payload string) error {
	if s.push == nil {
		return nil
	}
	var job pushJob
	if err := json.Unmarshal([]byte(payload), &job); err != nil {
		return fmt.Errorf("decode push job: %w", err)
	}
	var note models.UserNotification
	// Read or deleted in the meantime: the person knows.
	err := s.db.NewSelect().Model(&note).Where("id = ? AND read_at IS NULL", job.NotificationID).Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	var device models.PushDevice
	err = s.db.NewSelect().Model(&device).Where("push_device.id = ? AND push_device.user_id = ?", job.DeviceID, note.UserID).
		Join("JOIN user_sessions AS session ON session.id = push_device.session_id").
		Where("session.revoked_at IS NULL AND session.expires_at > ?", s.now()).
		Where("NOT EXISTS (SELECT 1 FROM users WHERE users.id = push_device.user_id AND users.disabled_at IS NOT NULL)").
		Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		// The phone signed out; a device whose session ended is of no more use.
		_, err = s.db.NewDelete().Model((*models.PushDevice)(nil)).Where("id = ?", job.DeviceID).Exec(ctx)
		return err
	}
	if err != nil {
		return err
	}
	err = s.push.SendPush(ctx, pushMessage(note, device))
	if errors.Is(err, ErrPushDeviceGone) {
		log.Printf("[Push] Device %s is gone; removing it", device.ID)
		_, err = s.db.NewDelete().Model((*models.PushDevice)(nil)).
			Where("id = ? AND installation_id = ?", device.ID, device.InstallationID).Exec(ctx)
	}
	return err
}

func pushMessage(note models.UserNotification, device models.PushDevice) PushMessage {
	facts := pushFacts(note.PayloadJSON)
	words := pushWordsEnglish
	if strings.HasPrefix(strings.ToLower(device.Language), "zh") {
		words = pushWordsChinese
	}
	title, body := words.of(note, facts)
	channel := pushChannelUpdates
	if note.Type == TypePostReminder {
		channel = pushChannelReminders
	}
	return PushMessage{
		InstallationID: device.InstallationID, Title: title, Body: body, Channel: channel,
		Data: map[string]string{
			"notification_id": note.ID, "workspace_id": note.WorkspaceID,
			"type": note.Type, "path": appPath(note, facts),
		},
	}
}

type facts map[string]any

func pushFacts(payload string) facts {
	values := facts{}
	_ = json.Unmarshal([]byte(payload), &values)
	return values
}

func (f facts) text(key string) string {
	value, _ := f[key].(string)
	return value
}

func (f facts) list(key string) string { return strings.Join(f.names(key), ", ") }

// names reads a list from a new event as well as from a stored one.
func (f facts) names(key string) []string {
	if names, ok := f[key].([]string); ok {
		return names
	}
	items, _ := f[key].([]any)
	names := make([]string, 0, len(items))
	for _, item := range items {
		if name, ok := item.(string); ok {
			names = append(names, name)
		}
	}
	return names
}

// appPath is the phone app's page for a notification, the one its
// notification list opens too.
func appPath(note models.UserNotification, f facts) string {
	post, account := url.PathEscape(f.text("publication_id")), url.PathEscape(f.text("account_id"))
	comment := url.PathEscape(f.text("engagement_id"))
	switch {
	case note.Type == TypePostReminder && post != "":
		return "/ready/" + post + "?channel=" + url.QueryEscape(f.text("account_id"))
	case note.Type == TypeFreeSlots:
		return "/posts"
	case note.Type == TypeAccountNeedsAttention && account != "":
		return "/channels/" + account + "/sign-in"
	case note.Type == TypePostReview && f.text("state") == "pending":
		return "/approvals"
	case comment != "":
		return "/community/" + comment
	case post != "":
		return "/post/" + post
	}
	return "/notifications"
}

// pushWords are the app's words for events, as its notification list has them
// (_look in apps/mobile/lib/features/account/notifications_page.dart).
type pushWords struct {
	live, liveOn, failed, failedOn, risk, signedOut, signedOutText string
	comment, mention, review, by, replyFailed, replyFailedText     string
	turn, turnText, slots, slot, slotsText                         string
	toReview, toReviewText, approved, approvedText, plannedText    string
	video, videoText, videoDueText, reply, replyText               string
	changes, changesText, invite, inviteText                       string
}

//nolint:dupl // One table of the same words per language.
var pushWordsEnglish = pushWords{
	live: "Your post is live", liveOn: "On %s",
	failed: "A post didn’t go out", failedOn: "Not on %s",
	risk: "A planned post is at risk", signedOut: "%s signed you out", signedOutText: "%s waits until you sign in again",
	comment: "New comment", mention: "Someone mentioned you", review: "New review", by: "%s on %s",
	replyFailed: "Your reply wasn’t sent", replyFailedText: "Open the Inbox and try again.",
	turn: "Your turn on %s", turnText: "Tap, and we copy the text and save your media for you.",
	slots: "%s free slots tomorrow", slot: "A free slot tomorrow", slotsText: "Fill one with an idea you already have.",
	toReview: "A post needs your OK", toReviewText: "Look at it and approve it, or ask for a change.",
	video: "A YouTube video needs your OK", videoText: "Look at it and approve it. It then goes out at its time.",
	videoDueText: "Its time has come. Approve it, and it goes out right away.",
	reply:        "A YouTube reply needs your OK", replyText: "It waits under the comment until you send it.",
	approved: "Your post is approved", approvedText: "You can plan it or post it now.", plannedText: "It’s planned and goes out by itself.",
	changes: "A change was asked for", changesText: "Read the comment and send a new version.",
	invite: "You’re invited to a workspace", inviteText: "Open PostMovo to look at it.",
}

//nolint:dupl // One table of the same words per language.
var pushWordsChinese = pushWords{
	live: "帖子已发出", liveOn: "已发到 %s",
	failed: "有帖子没发出去", failedOn: "%s 没有收到",
	risk: "有排好的帖子可能发不出去", signedOut: "%s 已登出", signedOutText: "%s 等你重新登录",
	comment: "新评论", mention: "有人提到你", review: "新评价", by: "%s，%s",
	replyFailed: "回复没有发出去", replyFailedText: "请到互动里再试一次。",
	turn: "轮到你发 %s 了", turnText: "点开就帮你复制文字、存好图片和视频。",
	slots: "明天有 %s 个空档", slot: "明天有一个空档", slotsText: "挑一个现成的灵感填上吧。",
	toReview: "有帖子等你确认", toReviewText: "看一看，通过或提出修改。",
	video: "有 YouTube 视频等你确认", videoText: "看一看，确认后到时间就发出。",
	videoDueText: "发布时间到了，确认后马上发出。",
	reply:        "有 YouTube 回复等你确认", replyText: "回复写好了，等你点发送。",
	approved: "帖子已通过", approvedText: "现在可以排期或直接发布。", plannedText: "已经排好，到时间自动发出。",
	changes: "对方希望修改", changesText: "看看意见，再发一版。",
	invite: "有人邀请你加入工作区", inviteText: "打开 PostMovo 看一看。",
}

//nolint:gocyclo // One line per kind of event.
func (w pushWords) of(note models.UserNotification, f facts) (title, body string) {
	network := capabilities.ProviderDisplayName(f.text("provider"))
	fill := func(format, value string) string {
		if value == "" {
			return ""
		}
		return fmt.Sprintf(format, value)
	}
	by := ""
	if author := f.text("author_name"); author != "" {
		by = fmt.Sprintf(w.by, author, network)
	}
	switch note.Type {
	case TypePostPublished:
		return w.live, fill(w.liveOn, f.list("successful_destinations"))
	case TypePublishFailed:
		return w.failed, fill(w.failedOn, f.list("failed_destinations"))
	case TypeAccountNeedsAttention:
		label := f.text("account_label")
		if label == "" {
			label = network
		}
		if atRisk, _ := f["scheduled_at_risk"].(bool); atRisk {
			return w.risk, fill(w.signedOutText, label)
		}
		return fmt.Sprintf(w.signedOut, network), fill(w.signedOutText, label)
	case TypeNewEngagement:
		switch f.text("activity_kind") {
		case "mention":
			return w.mention, by
		case "review":
			return w.review, by
		}
		return w.comment, by
	case TypeReplyFailed:
		return w.replyFailed, w.replyFailedText
	case TypePostReminder:
		return fmt.Sprintf(w.turn, network), w.turnText
	case TypeFreeSlots:
		if count := f.text("count"); count != "1" {
			return fmt.Sprintf(w.slots, count), w.slotsText
		}
		return w.slot, w.slotsText
	case TypePostReview:
		switch f.text("state") {
		case reviewStateYouTubeVideo:
			if due, _ := f["due"].(bool); due {
				return w.video, w.videoDueText
			}
			return w.video, w.videoText
		case reviewStateYouTubeReply:
			return w.reply, w.replyText
		case "approved":
			if planned, _ := f["scheduled"].(bool); planned {
				return w.approved, w.plannedText
			}
			return w.approved, w.approvedText
		case "changes_requested":
			return w.changes, f.saidBy(w.changesText)
		}
		return w.toReview, f.saidBy(w.toReviewText)
	case TypeWorkspaceInvite:
		return w.invite, w.inviteText
	}
	return note.Title, note.Body
}

// pushClock keeps the reminder job's time comparable with what is stored.
func pushClock(at time.Time) time.Time { return at.UTC().Truncate(time.Second) }
