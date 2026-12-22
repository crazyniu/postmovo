// PostMovo fork: the server writes notifications in OpenPost's words and
// points them at OpenPost's pages. This rewrites the ones PostMovo shows
// differently, where the list is read, so the bell, the Notifications page and
// their actions agree. Email keeps the server's text.
import type { components } from '#lib/api/types.js';
import { m } from '#lib/paraglide/messages.js';

type Notification = components['schemas']['UserNotification'];

interface Rewrite {
	title: () => string;
	body: () => string;
	action: () => string;
	href: (old: string) => string;
}

function postHref(old: string): string {
	const id = new URL(old, 'https://postmovo.invalid').searchParams.get('publication');
	return id ? `/publications/${encodeURIComponent(id)}` : '/publications';
}
const channelsHref = () => '/settings?tab=channels';
const communityHref = () => '/community';

// Keyed by the server's title: one type can carry several situations.
const rewrites = new Map<string, Rewrite>([
	[
		'Publication completed',
		{
			title: m.common_post_published,
			body: m.postmovo_notification_published_body,
			action: m.workspace_activation_view_publication,
			href: postHref
		}
	],
	[
		'Publication needs attention',
		{
			title: m.postmovo_notification_failed_title,
			body: m.postmovo_notification_failed_body,
			action: m.workspace_activation_view_publication,
			href: postHref
		}
	],
	[
		'Scheduled publication at risk',
		{
			title: m.postmovo_notification_at_risk_title,
			body: m.postmovo_notification_at_risk_body,
			action: m.postmovo_publish_reconnect_channel,
			href: channelsHref
		}
	],
	[
		'Connected account needs attention',
		{
			title: m.postmovo_notification_channel_title,
			body: m.postmovo_notification_channel_body,
			action: m.postmovo_publish_reconnect_channel,
			href: channelsHref
		}
	],
	[
		'New engagement',
		{
			title: m.postmovo_notification_comment_title,
			body: m.postmovo_notification_comment_body,
			action: m.postmovo_notification_open_community,
			href: communityHref
		}
	],
	[
		'New mention',
		{
			title: m.postmovo_notification_mention_title,
			body: m.postmovo_notification_mention_body,
			action: m.postmovo_notification_open_community,
			href: () => '/community?tab=mentions'
		}
	],
	[
		'Reply failed',
		{
			title: m.postmovo_notification_reply_failed_title,
			body: m.postmovo_notification_reply_failed_body,
			action: m.postmovo_notification_open_community,
			href: communityHref
		}
	]
]);

const rewrittenTypes = new Set([
	'post_published',
	'publish_failed',
	'account_needs_attention',
	'new_engagement',
	'reply_failed'
]);

export function localizeNotification(notification: Notification): Notification {
	if (!rewrittenTypes.has(notification.type)) return notification;
	const rewrite = rewrites.get(notification.title);
	if (!rewrite) return notification;
	const href = rewrite.href(notification.href);
	return {
		...notification,
		title: rewrite.title(),
		body: rewrite.body(),
		href,
		actions: (notification.actions ?? []).map((action) =>
			action.href === notification.href ? { ...action, label: rewrite.action(), href } : action
		)
	};
}
