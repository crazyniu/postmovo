// PostMovo fork: whether the composer can ask for approval in a workspace: the
// server has approvals, the person can edit, and somebody can approve.
import { createQuery } from '@tanstack/svelte-query';
import { workspaceTeamQueryOptions } from '@openpost/query-catalog';
import { workspaceSettingsQueryAPI } from '#lib/query/workspace-settings.ts';
import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
import { featureVisibilityQueryOptions } from '../shell.ts';

export function createApprovalAvailability(workspaceId: () => string) {
	const allowed = $derived(
		workspaceCtx.currentWorkspace?.id === workspaceId() &&
			Boolean(workspaceCtx.currentWorkspace?.can_edit) &&
			Boolean(workspaceCtx.currentWorkspace?.client_reviews_enabled)
	);
	const team = createQuery(() => ({
		...workspaceTeamQueryOptions(workspaceSettingsQueryAPI, workspaceId()),
		enabled: allowed
	}));
	return {
		get canRequest() {
			return (
				allowed &&
				(team.data?.members ?? []).some(
					(member) => member.role === 'approver' && member.status === 'active'
				)
			);
		}
	};
}

// Repost rules, the only setting an unsaved post has, belong to Automations.
export function createRepostRulesVisibility() {
	const visibility = createQuery(() => featureVisibilityQueryOptions());
	return {
		get shown() {
			return visibility.isSuccess && !(visibility.data.hidden ?? []).includes('automations');
		}
	};
}
