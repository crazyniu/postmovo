import { queryClient } from '#lib/query/client.ts';
import { featureVisibilityQueryOptions } from './shell.ts';

// PostMovo fork: Settings tabs that belong to an admin-only feature area.
// They leave the Settings rail for people the area is hidden from.
const settingsTabAreas = new Map<string, string>([
	['appearance', 'themes'],
	['brand', 'brand_kit'],
	['branding', 'app_branding'],
	['sso', 'sso'],
	['audit', 'audit_log'],
	['schedule', 'organization_settings'],
	['people', 'organization_settings'],
	['ownership', 'organization_settings']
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
