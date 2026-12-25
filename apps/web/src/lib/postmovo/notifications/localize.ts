// PostMovo fork: the server stores notifications in OpenPost's English words
// and points them at OpenPost's pages. This says them in the reader's language
// and points them at PostMovo's pages, where the list is read, so the bell, the
// Notifications page and their actions agree. The mails about the same events
// use the same messages (postmovo_notice.go).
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
	state?: string;
	scheduled?: boolean;
	due?: boolean;
	review_ids?: string[] | null;
	actor_name?: string;
	count?: string;
	text?: string;
	url?: string;
	workspace_name?: string;
	account_id?: string;
	publication_id?: string;
	rendition_id?: string;
}

interface Words {
	title: string;
	body: string;
	action: string;
}

interface Rewrite {
	title: () => string;
	body: (facts: Facts) => string;
	action: () => string;
	href: (old: string, facts: Facts) => string;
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

/** The channel's own panel, where it is signed in again. */
const channelsHref = (_: string, { account_id: account }: Facts) =>
	account ? `/connections?${new URLSearchParams({ account_id: account })}` : '/connections';
/** The post the comment is on, opened in the Inbox, when the event names it. */
const communityHref = (_: string, { publication_id: publication, rendition_id: post }: Facts) =>
	publication && post ? `/community?${new URLSearchParams({ post, publication })}` : '/community';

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
			href: () => '/community/mentions'
		}
	],
	[
		'New review',
		{
			title: m.postmovo_notice_business_review,
			body: m.postmovo_notice_business_review_body,
			action: m.postmovo_notification_open_community,
			href: communityHref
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
		'Comment not sent',
		{
			title: m.postmovo_notification_comment_send_failed_title,
			body: m.postmovo_notification_comment_send_failed_body,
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

/** The post or the wishes an event is about, after the name of whoever they come from. */
function saidBy({ actor_name: name, text }: Facts, otherwise: string): string {
	if (!text) return otherwise;
	return name ? `${name}: ${text}` : text;
}

function reviewWords(facts: Facts): Words | undefined {
	const { state, scheduled, due, review_ids: reviews, actor_name: name } = facts;
	const count = reviews?.length ?? 1;
	if (state === 'youtube_video') {
		return {
			title: m.postmovo_notice_video(),
			body: due ? m.postmovo_notice_video_due() : m.postmovo_notice_video_body(),
			action: m.postmovo_notice_video_open()
		};
	}
	if (state === 'youtube_reply') {
		return {
			title: m.postmovo_notice_prepared(),
			body: m.postmovo_notice_prepared_body(),
			action: m.postmovo_notice_prepared_open()
		};
	}
	if (state === 'pending') {
		return count > 1
			? {
					title: m.postmovo_notice_reviews({ count }),
					body: m.postmovo_notice_reviews_body(),
					action: m.postmovo_notice_review_open()
				}
			: {
					title: m.postmovo_notice_review(),
					body: saidBy(facts, m.postmovo_notice_review_body()),
					action: m.postmovo_notice_review_open()
				};
	}
	if (state === 'changes_requested') {
		return {
			title: m.review_changes_requested(),
			body: saidBy(facts, m.postmovo_notice_changes_body()),
			action: m.workspace_activation_view_publication()
		};
	}
	if (state !== 'approved') return undefined;
	if (count > 1) {
		return {
			title: m.postmovo_notice_approved_many({ count }),
			body: name ? m.postmovo_notice_approved_by({ name }) : m.postmovo_notice_approved_many_body(),
			action: m.postmovo_notice_posts_open()
		};
	}
	return {
		title: m.postmovo_notice_approved(),
		body: scheduled ? m.postmovo_notice_approved_scheduled() : m.postmovo_notice_approved_body(),
		action: m.workspace_activation_view_publication()
	};
}

/** Events told by their type and facts alone; they open the server's page. */
const wordsByType = new Map<string, (facts: Facts) => Words | undefined>([
	['post_review', reviewWords],
	[
		'free_slots',
		({ count }) =>
			count
				? {
						title:
							count === '1'
								? m.postmovo_notice_free_slot()
								: m.postmovo_notice_free_slots({ count }),
						body: m.postmovo_notice_free_slots_body(),
						action: m.postmovo_notice_open_calendar()
					}
				: undefined
	],
	[
		'post_reminder',
		({ provider, text }) =>
			provider
				? {
						title: m.postmovo_notice_turn({ network: getPlatformName(provider) }),
						body: text ?? '',
						action: m.common_open_post()
					}
				: undefined
	],
	[
		'webhook_failing',
		({ url, state }) =>
			url && URL.canParse(url)
				? {
						title:
							state === 'paused'
								? m.postmovo_notice_webhook_paused()
								: m.notifications_event_webhook_failing(),
						body:
							state === 'paused'
								? m.postmovo_notice_webhook_paused_body({ host: new URL(url).host })
								: m.postmovo_notice_webhook_body({ host: new URL(url).host }),
						action: m.postmovo_notice_webhook_open()
					}
				: undefined
	],
	[
		'workspace_invite',
		({ workspace_name: workspace }) =>
			workspace
				? {
						title: m.common_workspace_invitation(),
						body: m.postmovo_notice_invited({ workspace }),
						action: m.postmovo_notice_invite_open()
					}
				: undefined
	]
]);

function said(notification: Notification, words: Words, href: string): Notification {
	return {
		...notification,
		title: words.title,
		body: words.body,
		href,
		actions: (notification.actions ?? []).map((action) =>
			action.href === notification.href ? { ...action, label: words.action, href } : action
		)
	};
}

export function localizeNotification(notification: Notification): Notification {
	const facts = readFacts(notification);
	const words = wordsByType.get(notification.type)?.(facts);
	if (words) return said(notification, words, notification.href);
	const rewrite = rewrittenTypes.has(notification.type)
		? rewrites.get(notification.title)
		: undefined;
	if (!rewrite) return notification;
	return said(
		notification,
		{ title: rewrite.title(), body: rewrite.body(facts), action: rewrite.action() },
		rewrite.href(notification.href, facts)
	);
}
