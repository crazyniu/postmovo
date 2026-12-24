// PostMovo fork: what each notification is about, under its name, as in
// Buffer's Notifications page. Upstream lists the names only.
import { m } from '#lib/paraglide/messages.js';

const descriptions = new Map<string, () => string>([
	['post_review', m.postmovo_notify_post_review],
	['post_published', m.postmovo_notify_post_published],
	['publish_failed', m.postmovo_notify_publish_failed],
	['account_needs_attention', m.postmovo_notify_account_needs_attention],
	['post_reminder', m.postmovo_notify_post_reminder],
	['free_slots', m.postmovo_notify_free_slots],
	['new_engagement', m.postmovo_notify_new_engagement],
	['reply_failed', m.postmovo_notify_reply_failed],
	['webhook_failing', m.postmovo_notify_webhook_failing],
	['workspace_invite', m.postmovo_notify_workspace_invite]
]);

/** One sentence about a notification topic; empty for one this page does not know. */
export function notificationTopicDescription(topic: string): string {
	return descriptions.get(topic)?.() ?? '';
}
