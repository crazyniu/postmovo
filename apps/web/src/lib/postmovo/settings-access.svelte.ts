// PostMovo fork: who may open which Settings destination, shared by the
// Settings page and the Settings menu that replaces the app sidebar there.
import type { SettingsAccess } from '#lib/settings-navigation.ts';
import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
import { createPlanStanding } from './billing/plan-standing.svelte.ts';

export function createSettingsAccess() {
	const plan = createPlanStanding(() => workspaceCtx.currentWorkspace?.id ?? '');
	const current = $derived<SettingsAccess>({
		workspace: workspaceCtx.currentWorkspace,
		workspaceLoading: workspaceCtx.loading,
		plansOffered: !plan.loaded || plan.enabled
	});
	return {
		get current(): SettingsAccess {
			return current;
		}
	};
}
