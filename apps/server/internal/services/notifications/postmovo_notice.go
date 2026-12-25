package notifications

import (
	"context"
	"database/sql"
	"errors"
	"net/url"
	"strconv"
	"strings"

	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/capabilities"
	"github.com/openpost/backend/internal/models"
	"github.com/openpost/backend/internal/wording"
)

// PostMovo: a mail about an event says what the app's own list says about it
// (apps/web/src/lib/postmovo/notifications/localize.ts), in the language its
// reader uses the app in, and its button opens the same page.

type notice struct{ title, body, action, href string }

// inReadersWords turns an event into the mail its recipient gets.
func inReadersWords(ctx context.Context, db bun.IDB, input createInput) (createInput, error) {
	language, err := readerLanguage(ctx, db, input.UserID)
	if err != nil {
		return input, err
	}
	text := noticeOf(wording.In(language), input.Type, input.Payload)
	if text.title == "" {
		return input, nil
	}
	input.Title, input.Body, input.ActionLabel = text.title, text.body, text.action
	if text.href != "" {
		input.Href = text.href
	}
	return input, nil
}

// inWorkspace names the workspace a mail is about in its address: its reader may
// have another one open, where the page shows nothing of what the mail says.
func inWorkspace(href, workspaceID string) string {
	parsed, err := url.Parse(href)
	if err != nil || href == "" || workspaceID == "" || parsed.Query().Has("workspace_id") {
		return href
	}
	separator := "?"
	if parsed.RawQuery != "" {
		separator = "&"
	}
	return href + separator + "workspace_id=" + url.QueryEscape(workspaceID)
}

// commentsAddress is the post a comment is on, opened in the Inbox, or the
// Inbox when the event names no post.
func commentsAddress(f facts) string {
	post := models.Rendition{ID: f.text("rendition_id"), PublicationID: f.text("publication_id")}
	if post.ID == "" || post.PublicationID == "" {
		return "/community"
	}
	return CommentsPath(post)
}

// readerLanguage is the language a person last read the app in, empty when the
// app has not told yet.
func readerLanguage(ctx context.Context, db bun.IDB, userID string) (string, error) {
	var language string
	err := db.NewSelect().Model((*models.User)(nil)).Column("language").Where("id = ?", userID).Scan(ctx, &language)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return language, err
}

// invitedLanguage is the invited person's own when they have an account, else
// the language of whoever invites them.
func invitedLanguage(ctx context.Context, db bun.IDB, input WorkspaceInvitationEmailInput) (string, error) {
	var language string
	err := db.NewSelect().Model((*models.User)(nil)).Column("language").
		Where("email = ?", strings.ToLower(strings.TrimSpace(input.Recipient))).Scan(ctx, &language)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}
	if language == "" {
		language = input.InviterLanguage
	}
	return language, nil
}

// noticeOf is empty for an event whose stored words are already the person's own.
func noticeOf(w wording.Words, topic string, f facts) notice {
	switch topic {
	case TypePostPublished, TypePublishFailed:
		return postNotice(w, topic, f)
	case TypeAccountNeedsAttention:
		return channelNotice(w, f)
	case TypeNewEngagement:
		return commentNotice(w, f)
	case TypeReplyFailed:
		return replyNotice(w, f)
	case TypePostReview:
		return reviewNotice(w, f)
	case TypeFreeSlots:
		text := notice{
			title: w.Say("postmovo_notice_free_slots", "count", f.text("count")),
			body:  w.Say("postmovo_notice_free_slots_body"), action: w.Say("postmovo_notice_open_calendar"),
		}
		if f.text("count") == "1" {
			text.title = w.Say("postmovo_notice_free_slot")
		}
		return text
	case TypePostReminder:
		return notice{
			title: w.Say("postmovo_notice_turn", "network", capabilities.ProviderDisplayName(f.text("provider"))),
			body:  f.text("text"), action: w.Say("common_open_post"),
		}
	case TypeWebhookFailing:
		return webhookNotice(w, f)
	}
	return notice{}
}

func webhookNotice(w wording.Words, f facts) notice {
	host := f.text("url")
	if parsed, err := url.Parse(host); err == nil && parsed.Host != "" {
		host = parsed.Host
	}
	text := notice{
		title: w.Say("notifications_event_webhook_failing"),
		body:  w.Say("postmovo_notice_webhook_body", "host", host), action: w.Say("postmovo_notice_webhook_open"),
	}
	if f.text("state") == webhookPaused {
		text.title = w.Say("postmovo_notice_webhook_paused")
		text.body = w.Say("postmovo_notice_webhook_paused_body", "host", host)
	}
	return text
}

func postNotice(w wording.Words, topic string, f facts) notice {
	text := notice{
		title: w.Say("common_post_published"), body: w.Say("postmovo_notification_published_body"),
		action: w.Say("workspace_activation_view_publication"),
		href:   "/publications/" + url.PathEscape(f.text("publication_id")),
	}
	sent, missing := w.List(f.names("successful_destinations")), w.List(f.names("failed_destinations"))
	switch {
	case topic == TypePublishFailed && missing != "":
		text.title, text.body = w.Say("postmovo_notification_failed_title"), w.Say("postmovo_notification_failed_on", "channels", missing)
	case topic == TypePublishFailed:
		text.title, text.body = w.Say("postmovo_notification_failed_title"), w.Say("postmovo_notification_failed_body")
	case sent != "":
		text.body = w.Say("postmovo_notification_published_on", "channels", sent)
	}
	return text
}

func channelNotice(w wording.Words, f facts) notice {
	text := notice{
		title: w.Say("postmovo_notification_channel_title"), body: w.Say("postmovo_notification_channel_body"),
		action: w.Say("postmovo_publish_reconnect_channel"), href: channelAddress(f),
	}
	channel := f.text("account_label")
	if provider := f.text("provider"); channel != "" && provider != "" {
		channel = capabilities.ProviderDisplayName(provider) + " " + channel
	}
	atRisk, _ := f["scheduled_at_risk"].(bool)
	switch {
	case atRisk && channel != "":
		text.title, text.body = w.Say("postmovo_notification_at_risk_title"), w.Say("postmovo_notification_at_risk_on", "channel", channel)
	case atRisk:
		text.title, text.body = w.Say("postmovo_notification_at_risk_title"), w.Say("postmovo_notification_at_risk_body")
	case channel != "":
		text.body = w.Say("postmovo_notification_channel_paused", "channel", channel)
	}
	return text
}

// channelAddress is the channel's own panel, where it is signed in again.
func channelAddress(f facts) string {
	if account := f.text("account_id"); account != "" {
		return "/settings?tab=channels&account_id=" + url.QueryEscape(account)
	}
	return "/settings?tab=channels"
}

func commentNotice(w wording.Words, f facts) notice {
	author, network := f.text("author_name"), capabilities.ProviderDisplayName(f.text("provider"))
	named := author != "" && f.text("provider") != ""
	text := notice{action: w.Say("postmovo_notification_open_community"), href: commentsAddress(f)}
	switch f.text("activity_kind") {
	case "mention":
		text.title, text.body = w.Say("postmovo_notification_mention_title"), w.Say("postmovo_notification_mention_body")
		text.href = "/community?tab=mentions"
		if named {
			text.body = w.Say("postmovo_notification_mention_by", "author", author, "network", network)
		}
	case "review":
		text.title, text.body = w.Say("postmovo_notice_business_review"), w.Say("postmovo_notice_business_review_body")
	default:
		text.title, text.body = w.Say("postmovo_notification_comment_title"), w.Say("postmovo_notification_comment_body")
		if named {
			text.body = w.Say("postmovo_notification_comment_by", "author", author, "network", network)
		}
	}
	return text
}

func replyNotice(w wording.Words, f facts) notice {
	text := notice{action: w.Say("postmovo_notification_open_community"), href: commentsAddress(f)}
	switch f.text("action") {
	case "", "reply":
		text.title, text.body = w.Say("postmovo_notification_reply_failed_title"), w.Say("postmovo_notification_reply_failed_body")
	case "comment":
		text.title, text.body = w.Say("postmovo_notification_comment_send_failed_title"), w.Say("postmovo_notification_comment_send_failed_body")
	case "delete":
		text.title, text.body = w.Say("postmovo_notification_comment_delete_failed_title"), w.Say("postmovo_notification_comment_delete_failed_body")
	default:
		text.title, text.body = w.Say("postmovo_notification_comment_change_failed_title"), w.Say("postmovo_notification_comment_change_failed_body")
	}
	return text
}

func reviewNotice(w wording.Words, f facts) notice {
	posts := len(f.names("review_ids"))
	count := strconv.Itoa(posts)
	switch f.text("state") {
	case "approved":
		if posts < 2 {
			text := notice{title: w.Say("postmovo_notice_approved"), body: w.Say("postmovo_notice_approved_body"), action: w.Say("workspace_activation_view_publication")}
			if scheduled, _ := f["scheduled"].(bool); scheduled {
				text.body = w.Say("postmovo_notice_approved_scheduled")
			}
			return text
		}
		text := notice{
			title: w.Say("postmovo_notice_approved_many", "count", count),
			body:  w.Say("postmovo_notice_approved_many_body"), action: w.Say("postmovo_notice_posts_open"),
		}
		if name := f.text("actor_name"); name != "" {
			text.body = w.Say("postmovo_notice_approved_by", "name", name)
		}
		return text
	case "changes_requested":
		return notice{title: w.Say("review_changes_requested"), body: f.saidBy(w.Say("postmovo_notice_changes_body")), action: w.Say("workspace_activation_view_publication")}
	case reviewStateYouTubeVideo:
		text := notice{title: w.Say("postmovo_notice_video"), body: w.Say("postmovo_notice_video_body"), action: w.Say("postmovo_notice_video_open")}
		if due, _ := f["due"].(bool); due {
			text.body = w.Say("postmovo_notice_video_due")
		}
		return text
	case reviewStateYouTubeReply:
		return notice{title: w.Say("postmovo_notice_prepared"), body: w.Say("postmovo_notice_prepared_body"), action: w.Say("postmovo_notice_prepared_open")}
	}
	if posts < 2 {
		return notice{title: w.Say("postmovo_notice_review"), body: f.saidBy(w.Say("postmovo_notice_review_body")), action: w.Say("postmovo_notice_review_open")}
	}
	return notice{
		title: w.Say("postmovo_notice_reviews", "count", count),
		body:  w.Say("postmovo_notice_reviews_body"), action: w.Say("postmovo_notice_review_open"),
	}
}

// saidBy quotes the post or the wishes the event is about, after the name of
// whoever they come from. Without a quote it says the general sentence.
func (f facts) saidBy(otherwise string) string {
	name, text := f.text("actor_name"), f.text("text")
	switch {
	case text == "":
		return otherwise
	case name == "":
		return text
	}
	return name + ": " + text
}
