// PostMovo fork: the server writes notifications in OpenPost's words and
// points them at OpenPost's pages. This rewrites the ones PostMovo shows
// differently, where the list is read, so the bell, the Notifications page and
// their actions agree. Email keeps the server's text.
import type { components } from '#lib/api/types.js';
import { getLocaleTag } from '#lib/i18n.ts';
import { m } from '#lib/paraglide/messages.js';
import { getPlatformName } from '#lib/utils.ts';

type Notification = components['schemas']['UserNotification'];

/** What the server stores about the event; which ones are present depends on the type. */
interface Facts {
	provider?: string;
	account_label?: string;
	author_name?: string;
	successful_destinations?: string[] | null;
	failed_destinations?: string[] | null;
}

interface Rewrite {
	title: () => string;
	body: (facts: Facts) => string;
	action: () => string;
	href: (old: string) => string;
}

function postHref(old: string): string {
	const id = new URL(old, 'https://postmovo.invalid').searchParams.get('publication');
	return id ? `/publications/${encodeURIComponent(id)}` : '/publications';
}

function readFacts(notification: Notification): Facts {
	try {
		// SAFETY: the server marshals this object itself; every field read here is optional.
		return (JSON.parse(notification.payload_json) as Facts | null) ?? {};
	} catch {
		return {};
	}
}

function channelName(facts: Facts): string {
	if (!facts.account_label) return '';
	return facts.provider
		? `${getPlatformName(facts.provider)} ${facts.account_label}`
		: facts.account_label;
}

function listed(names: string[] | null | undefined): string {
	return names?.length ? new Intl.ListFormat(getLocaleTag()).format(names) : '';
}

const channelsHref = () => '/settings?tab=channels';
const communityHref = () => '/community';

// Keyed by the server's title: one type can carry several situations.
const rewrites = new Map<string, Rewrite>([
	[
		'Publication completed',
		{
			title: m.common_post_published,
			body: (facts) => {
				const channels = listed(facts.successful_destinations);
				return channels
					? m.postmovo_notification_published_on({ channels })
					: m.postmovo_notification_published_body();
			},
			action: m.workspace_activation_view_publication,
			href: postHref
		}
	],
	[
		'Publication needs attention',
		{
			title: m.postmovo_notification_failed_title,
			body: (facts) => {
				const channels = listed(facts.failed_destinations);
				return channels
					? m.postmovo_notification_failed_on({ channels })
					: m.postmovo_notification_failed_body();
			},
			action: m.workspace_activation_view_publication,
			href: postHref
		}
	],
	[
		'Scheduled publication at risk',
		{
			title: m.postmovo_notification_at_risk_title,
			body: (facts) => {
				const channel = channelName(facts);
				return channel
					? m.postmovo_notification_at_risk_on({ channel })
					: m.postmovo_notification_at_risk_body();
			},
			action: m.postmovo_publish_reconnect_channel,
			href: channelsHref
		}
	],
	[
		'Connected account needs attention',
		{
			title: m.postmovo_notification_channel_title,
			body: (facts) => {
				const channel = channelName(facts);
				return channel
					? m.postmovo_notification_channel_paused({ channel })
					: m.postmovo_notification_channel_body();
			},
			action: m.postmovo_publish_reconnect_channel,
			href: channelsHref
		}
	],
	[
		'New engagement',
		{
			title: m.postmovo_notification_comment_title,
			body: ({ author_name: author, provider }) =>
				author && provider
					? m.postmovo_notification_comment_by({ author, network: getPlatformName(provider) })
					: m.postmovo_notification_comment_body(),
			action: m.postmovo_notification_open_community,
			href: communityHref
		}
	],
	[
		'New mention',
		{
			title: m.postmovo_notification_mention_title,
			body: ({ author_name: author, provider }) =>
				author && provider
					? m.postmovo_notification_mention_by({ author, network: getPlatformName(provider) })
					: m.postmovo_notification_mention_body(),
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
	],
	[
		'Comment not deleted',
		{
			title: m.postmovo_notification_comment_delete_failed_title,
			body: m.postmovo_notification_comment_delete_failed_body,
			action: m.postmovo_notification_open_community,
			href: communityHref
		}
	],
	[
		'Comment not updated',
		{
			title: m.postmovo_notification_comment_change_failed_title,
			body: m.postmovo_notification_comment_change_failed_body,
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
		body: rewrite.body(readFacts(notification)),
		href,
		actions: (notification.actions ?? []).map((action) =>
			action.href === notification.href ? { ...action, label: rewrite.action(), href } : action
		)
	};
}
