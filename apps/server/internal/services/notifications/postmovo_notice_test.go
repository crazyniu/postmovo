package notifications

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/services/crypto"
	"github.com/openpost/backend/internal/wording"
)

func TestNoticeSaysWhatHappenedInEveryLanguage(t *testing.T) {
	for name, test := range map[string]struct {
		topic string
		facts facts
		want  notice
	}{
		"published": {
			TypePostPublished, facts{"publication_id": "p 1", "successful_destinations": []string{"Bluesky @a", "X @b"}},
			notice{"Post published", "It went out on Bluesky @a, X @b.", "View post", "/publications/p%201"},
		},
		"failed on some": {
			TypePublishFailed, facts{"publication_id": "p1", "successful_destinations": []string{"Bluesky @a"}, "failed_destinations": []string{"X @b"}},
			notice{"Post needs attention", "It could not be published to X @b.", "View post", "/publications/p1"},
		},
		"channel": {
			TypeAccountNeedsAttention, facts{"provider": "youtube", "account_label": "@a", "account_id": "a 1"},
			notice{"Channel needs reconnecting", "YouTube @a stops publishing until you reconnect it.", "Reconnect channel", "/settings?tab=channels&account_id=a+1"},
		},
		"channel with a post waiting": {
			TypeAccountNeedsAttention, facts{"provider": "youtube", "account_label": "@a", "scheduled_at_risk": true},
			notice{"Scheduled post at risk", "Reconnect YouTube @a before its next scheduled post.", "Reconnect channel", "/settings?tab=channels"},
		},
		"comment": {
			TypeNewEngagement, facts{"provider": "threads", "author_name": "@c"},
			notice{"New comment", "@c replied to your post on Threads.", "Open Inbox", "/community"},
		},
		"comment on a known post": {
			TypeNewEngagement, facts{"provider": "threads", "author_name": "@c", "rendition_id": "r", "publication_id": "p"},
			notice{"New comment", "@c replied to your post on Threads.", "Open Inbox", "/community?post=r&publication=p"},
		},
		"mention": {
			TypeNewEngagement, facts{"provider": "threads", "author_name": "@c", "activity_kind": "mention"},
			notice{"New mention", "@c mentioned you on Threads.", "Open Inbox", "/community?tab=mentions"},
		},
		"reply": {
			TypeReplyFailed, facts{"rendition_id": "r", "publication_id": "p"},
			notice{"Reply not sent", "Your reply could not be sent. Try again in the Inbox.", "Open Inbox", "/community?post=r&publication=p"},
		},
		"comment of our own": {
			TypeReplyFailed, facts{"action": "comment", "rendition_id": "r", "publication_id": "p"},
			notice{"Comment not sent", "Your comment could not be sent. Try again in the Inbox.", "Open Inbox", "/community?post=r&publication=p"},
		},
		"posts to review": {
			TypePostReview, facts{"state": "pending", "review_ids": []string{"a", "b"}},
			notice{"2 posts ready for your review", "Approve them or ask for changes.", "Review now", ""},
		},
		"a post to review": {
			TypePostReview, facts{"state": "pending", "review_id": "a", "actor_name": "Mia", "text": "Opening day"},
			notice{"Post ready for your review", "Mia: Opening day", "Review now", ""},
		},
		"approved by a client": {
			TypePostReview, facts{"state": "approved", "review_ids": []string{"a", "b"}, "actor_name": "Mia"},
			notice{"2 posts approved", "Mia approved them. They’re scheduled and go out by themselves.", "View posts", ""},
		},
		"approved and scheduled": {
			TypePostReview, facts{"state": "approved", "scheduled": true},
			notice{"Post approved", "It’s scheduled and goes out by itself.", "View post", ""},
		},
		"approved but not scheduled": {
			TypePostReview, facts{"state": "approved"},
			notice{"Post approved", "It isn’t scheduled yet. Open it to schedule or publish it.", "View post", ""},
		},
		"changes": {
			TypePostReview, facts{"state": "changes_requested"},
			notice{"Changes requested", "Read the feedback and send a new version for review.", "View post", ""},
		},
		"changes in the reviewer’s words": {
			TypePostReview, facts{"state": "changes_requested", "actor_name": "Mia", "text": "Use the new price."},
			notice{"Changes requested", "Mia: Use the new price.", "View post", ""},
		},
		"a YouTube video to approve": {
			TypePostReview, facts{"state": "youtube_video"},
			notice{"A YouTube video needs your OK", "Look at it and approve it. It then goes out at its time.", "Look at the video", ""},
		},
		"a YouTube video whose time has come": {
			TypePostReview, facts{"state": "youtube_video", "due": true},
			notice{"A YouTube video needs your OK", "Its time has come. Approve it, and it goes out right away.", "Look at the video", ""},
		},
		"a YouTube reply to send": {
			TypePostReview, facts{"state": "youtube_reply"},
			notice{"A YouTube reply needs your OK", "It waits under its comment in the Inbox until you send it.", "Look at the reply", ""},
		},
		"a free slot": {
			TypeFreeSlots, facts{"count": "1"},
			notice{"A free slot tomorrow", "Tomorrow’s queue has room for another post.", "Open calendar", ""},
		},
		"your turn": {
			TypePostReminder, facts{"provider": "youtube", "text": "Opening day"},
			notice{"Your turn on YouTube", "Opening day", "Open post", ""},
		},
		"webhook": {
			TypeWebhookFailing, facts{"url": "https://hooks.example.com/in?key=1"},
			notice{
				"Webhook keeps failing",
				"PostMovo couldn’t deliver events to hooks.example.com several times in a row. Check the endpoint, then resend the failed deliveries.",
				"Open webhooks", "",
			},
		},
	} {
		t.Run(name, func(t *testing.T) {
			require.Equal(t, test.want, noticeOf(wording.In("en"), test.topic, test.facts))
			for _, language := range []string{"ar", "de", "es", "fr", "it", "ja", "ko", "pl", "pt", "pt-BR", "ru", "sk", "tr", "zh", "zh-TW"} {
				said := noticeOf(wording.In(language), test.topic, test.facts)
				require.NotEqual(t, test.want.title, said.title, language)
				require.NotContains(t, said.title+said.body+said.action, "{", language)
				require.Equal(t, test.want.href, said.href, language)
			}
		})
	}
	require.Empty(t, noticeOf(wording.In("en"), TypeWorkspaceInvite, facts{}), "the invitation mail has its own words")
}

func TestAPausedWebhookIsToldApartFromAFailingOne(t *testing.T) {
	address := "https://hooks.example.com/in?key=1"
	said := noticeOf(wording.In("en"), TypeWebhookFailing, facts{"url": address, "state": webhookPaused})
	require.Equal(t, "Webhook paused", said.title)
	require.Equal(t, "hooks.example.com took no event for a day, so PostMovo stopped sending to it. Repair it, then switch it on again.", said.body)
	failing, err := NewWebhookFailingOutcome(WebhookFailingFacts{RecipientUserID: "user-1", WorkspaceID: "ws-1", WebhookID: "hook", URL: address, Streak: "1"})
	require.NoError(t, err)
	paused, err := NewWebhookFailingOutcome(WebhookFailingFacts{RecipientUserID: "user-1", WorkspaceID: "ws-1", WebhookID: "hook", URL: address, Streak: "1", Paused: true})
	require.NoError(t, err)
	require.NotEqual(t, failing, paused, "the notice of the pause is not taken for the one already sent")
}

func setLanguage(t *testing.T, db *bun.DB, language string) {
	t.Helper()
	_, err := db.NewUpdate().Model((*models.User)(nil)).Set("language = ?", language).Where("id = 'user-1'").Exec(t.Context())
	require.NoError(t, err)
}

func onlyMailJob(t *testing.T, db *bun.DB) emailDeliveryJob {
	t.Helper()
	var jobs []models.Job
	require.NoError(t, db.NewSelect().Model(&jobs).Where("type = ?", JobTypeEmailDelivery).Scan(t.Context()))
	require.Len(t, jobs, 1)
	var mail emailDeliveryJob
	require.NoError(t, json.Unmarshal([]byte(jobs[0].Payload), &mail))
	return mail
}

func TestAnEventIsMailedInTheReadersLanguageAndListedForTheApps(t *testing.T) {
	db := notificationsTestDB(t)
	service := NewService(db, Options{EmailDelivery: &recordingNotificationSender{}})
	_, err := service.UpdatePreferences(t.Context(), "user-1", Preferences{TypePublishFailed: {InApp: true, EmailFrequency: EmailFrequencyImmediate}})
	require.NoError(t, err)
	setLanguage(t, db, "de")
	recordFailure(t, service, "delivery-1")

	mail := onlyMailJob(t, db)
	require.Equal(t, "Beitrag benötigt Aufmerksamkeit", mail.Title)
	require.Contains(t, mail.Body, "LinkedIn")
	require.Equal(t, "/publications/post-1?workspace_id=workspace-1", mail.Href, "its reader may have another workspace open")
	page, err := service.List(t.Context(), "user-1", "workspace-1", "", "", 10)
	require.NoError(t, err)
	require.Len(t, page.Items, 1)
	// The web and the phone app know the event by this title and say it themselves.
	require.Equal(t, "Publication needs attention", page.Items[0].Title)
}

func TestAnInvitationIsReadInTheInvitedPersonsLanguage(t *testing.T) {
	for name, test := range map[string]struct{ recipient, own, want string }{
		"their own":                   {" One@Example.com", "ja", "ja"},
		"not known yet":               {"one@example.com", "", "fr"},
		"somebody without an account": {"new@example.com", "ja", "fr"},
	} {
		t.Run(name, func(t *testing.T) {
			db := notificationsTestDB(t)
			setLanguage(t, db, test.own)
			service := NewService(db, Options{
				EmailDelivery: &recordingNotificationSender{}, Encryptor: crypto.NewTokenEncryptor("invitation-language-test"), PublicURL: "https://app.example.com",
			})
			delivery, err := service.EnqueueWorkspaceInvitation(t.Context(), WorkspaceInvitationEmailInput{
				InvitationID: "invitation-1", WorkspaceID: "workspace-1", Recipient: test.recipient, WorkspaceName: "One", InviterName: "Mia",
				InviterLanguage: "fr", Role: models.WorkspaceRoleEditor, ExpiresAt: time.Now().UTC().Add(time.Hour), RawToken: "token", DeliveryKey: "key",
			})
			require.NoError(t, err)
			require.Equal(t, EmailDeliveryQueued, delivery.Status)
			require.Equal(t, test.want, onlyMailJob(t, db).Language)
		})
	}
}
