// PostMovo fork: what each notification is about, under its name, as in
// Buffer's Notifications page. Upstream lists the names only.
import { m } from '#lib/paraglide/messages.js';

const descriptions = new Map<string, () => string>([
	['post_review', m.postmovo_notify_post_review],
	['post_published', m.postmovo_notify_post_published],
	['publish_failed', m.postmovo_notify_publish_failed],
	['account_needs_attention', m.postmovo_notify_account_needs_attention],
	['new_engagement', m.postmovo_notify_new_engagement],
	['new_message', m.postmovo_notify_new_message],
	['reply_failed', m.postmovo_notify_reply_failed],
	['webhook_failing', m.postmovo_notify_webhook_failing],
	['workspace_invite', m.postmovo_notify_workspace_invite],
	['ownership_transfer', m.postmovo_notify_ownership_transfer],
	['security_action', m.postmovo_notify_security_action],
	['access_changed', m.postmovo_notify_access_changed],
	['critical_billing', m.postmovo_notify_critical_billing]
]);

/** One sentence about a notification topic; empty for one this page does not know. */
export function notificationTopicDescription(topic: string): string {
	return descriptions.get(topic)?.() ?? '';
}
