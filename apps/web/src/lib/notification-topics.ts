import { m } from '#lib/paraglide/messages.js';
import type { components } from '#lib/api/types.js';
import type { ThemeIconRole } from '@openpost/ui/themes/index';
import type { ProtectedIconRole } from '@openpost/ui/themes/icons/index';

export type NotificationTopicDefinition = components['schemas']['TopicDefinition'];
export type NotificationEmailFrequency = 'off' | 'immediate' | 'daily';

const notificationPresentation = {
	post_review: {
		label: m.notifications_event_post_review,
		icon: { kind: 'theme', role: 'feedback' }
	},
	post_published: {
		label: m.common_post_published,
		icon: { kind: 'protected', role: 'success' }
	},
	publish_failed: {
		label: m.notifications_event_publish_failed,
		icon: { kind: 'protected', role: 'error' }
	},
	account_needs_attention: {
		label: m.notifications_event_account_needs_attention,
		icon: { kind: 'theme', role: 'user' }
	},
	post_reminder: {
		label: m.notifications_event_post_reminder,
		icon: { kind: 'theme', role: 'notification' }
	},
	free_slots: {
		label: m.notifications_event_free_slots,
		icon: { kind: 'theme', role: 'notification' }
	},
	new_engagement: {
		label: m.notifications_event_new_engagement,
		icon: { kind: 'theme', role: 'feedback' }
	},
	reply_failed: {
		label: m.notifications_event_reply_failed,
		icon: { kind: 'theme', role: 'reply' }
	},
	// PostMovo fork: a workspace webhook endpoint that keeps failing.
	webhook_failing: {
		label: m.notifications_event_webhook_failing,
		icon: { kind: 'protected', role: 'error' }
	},
	workspace_invite: {
		label: m.common_workspace_invitation,
		icon: { kind: 'theme', role: 'growth' }
	}
} as const;

type KnownNotificationTopic = keyof typeof notificationPresentation;

export function notificationTopicGroups(definitions: NotificationTopicDefinition[]) {
	const groups = new Map<string, NotificationTopicDefinition[]>();
	for (const definition of definitions) {
		groups.set(definition.group, [...(groups.get(definition.group) ?? []), definition]);
	}
	return [...groups].map(([id, topics]) => ({ id, label: groupLabel(id), topics }));
}

export function notificationTopicEmailFrequencies(
	definition: NotificationTopicDefinition
): NotificationEmailFrequency[] {
	return (definition.email_frequencies ?? []).filter(
		(frequency): frequency is NotificationEmailFrequency =>
			frequency === 'off' || frequency === 'immediate' || frequency === 'daily'
	);
}

function groupLabel(group: string): string {
	if (group === 'publishing') return m.notifications_group_publishing();
	if (group === 'conversations') return m.notifications_group_conversations();
	if (group === 'workspace') return m.settings_workspace();
	return m.notifications_type_unknown();
}

export function notificationTopicLabel(type: string): string {
	return isKnownNotificationTopic(type)
		? notificationPresentation[type].label()
		: m.notifications_type_unknown();
}

export type NotificationTopicIcon =
	| { kind: 'theme'; role: ThemeIconRole }
	| { kind: 'protected'; role: ProtectedIconRole };

export function notificationTopicIcon(type: string): NotificationTopicIcon {
	return isKnownNotificationTopic(type)
		? notificationPresentation[type].icon
		: { kind: 'theme', role: 'notification' };
}

export type NotificationTone = 'error' | 'warning' | 'success' | 'neutral';

const TONES = new Map<string, NotificationTone>([
	['publish_failed', 'error'],
	['reply_failed', 'error'],
	['webhook_failing', 'error'],
	['account_needs_attention', 'warning'],
	['post_published', 'success']
]);

/** How loudly a notification's icon reads: failures stand out from routine news. */
export function notificationTopicTone(type: string): NotificationTone {
	return TONES.get(type) ?? 'neutral';
}

export function isKnownNotificationTopic(type: string): type is KnownNotificationTopic {
	return type in notificationPresentation;
}
