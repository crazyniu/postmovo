// PostMovo fork: the zone every publish time is shown in, so a post reads the
// same in the queue, the calendar, its record and its activity.
import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
import { viewTimeZone, viewZoneKey } from './time-zone.ts';

/** The current workspace's zone, or undefined (the browser's) until its settings are known. */
export function publishTimeZone(): string | undefined {
	const id = workspaceCtx.currentWorkspace?.id ?? '';
	if (!id || workspaceCtx.settingsWorkspaceID !== id) return undefined;
	return viewTimeZone(
		localStorage.getItem(viewZoneKey(id)),
		workspaceCtx.settings.timezone || 'UTC'
	);
}
