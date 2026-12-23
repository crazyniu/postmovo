import { queryClient } from '#lib/query/client.ts';
import { featureVisibilityQueryOptions } from './shell.ts';

// PostMovo fork: Settings tabs that belong to an admin-only feature area.
// They leave the Settings rail where the area is hidden.
const settingsTabAreas = new Map<string, string>([
	['channel-groups', 'social_sets'],
	['branding', 'app_branding'],
	['sso', 'sso'],
	['audit', 'audit_log'],
	['schedule', 'organization_settings'],
	['people', 'organization_settings'],
	['ownership', 'organization_settings'],
	['instance', 'instance_settings'],
	['configuration', 'instance_settings'],
	['ai-prompts', 'instance_settings'],
	['users', 'instance_settings'],
	['instance-audit', 'instance_settings']
]);

export function settingsTabHidden(tab: string, hiddenAreas: readonly string[] | undefined) {
	const area = settingsTabAreas.get(tab);
	return area !== undefined && (hiddenAreas ?? []).includes(area);
}

// The hidden areas the shell already loaded, for code outside components.
export function cachedHiddenAreas(): readonly string[] | undefined {
	return (
		queryClient.getQueryData<{ hidden?: string[] | null }>(featureVisibilityQueryOptions().queryKey)
			?.hidden ?? undefined
	);
}

// A settings section of an admin-only area shows once visibility has loaded
// and the area is not hidden, so hidden sections never flash in.
export function settingsSectionShown(area: string, hiddenAreas: readonly string[] | undefined) {
	return hiddenAreas !== undefined && !hiddenAreas.includes(area);
}

// Notification topics that belong to an admin-only area.
const topicAreas = new Map<string, string>([
	['workflow_approval', 'automations'],
	['new_message', 'messages']
]);

export function visibleNotificationTopics<T extends { id: string }>(
	topics: readonly T[],
	hiddenAreas: readonly string[] | undefined
): T[] {
	return topics.filter((topic) => {
		const area = topicAreas.get(topic.id);
		return area === undefined || settingsSectionShown(area, hiddenAreas);
	});
}
