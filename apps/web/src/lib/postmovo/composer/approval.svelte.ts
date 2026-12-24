// PostMovo fork: whether the composer can ask for approval in a workspace: the
// server has approvals, the person can edit, and somebody else can approve.
import { createQuery } from '@tanstack/svelte-query';
import { workspaceTeamQueryOptions } from '@openpost/query-catalog';
import { workspaceSettingsQueryAPI } from '#lib/query/workspace-settings.ts';
import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
import { approversFor } from '#lib/postmovo/team/approvers.ts';

export function createApprovalAvailability(
	workspaceId: () => string,
	userId: () => string | undefined
) {
	const allowed = $derived(
		workspaceCtx.currentWorkspace?.id === workspaceId() &&
			Boolean(workspaceCtx.currentWorkspace?.can_edit) &&
			Boolean(workspaceCtx.currentWorkspace?.client_reviews_enabled)
	);
	const team = createQuery(() => ({
		...workspaceTeamQueryOptions(workspaceSettingsQueryAPI, workspaceId()),
		enabled: allowed
	}));
	const canRequest = $derived(allowed && approversFor(team.data?.members, userId()).length > 0);
	return {
		get canRequest() {
			return canRequest;
		},
		/** Every post needs approval here, and this person cannot give it. */
		get comesFirst() {
			return (
				canRequest &&
				workspaceCtx.savedSettings.require_client_review &&
				!workspaceCtx.currentWorkspace?.can_approve
			);
		}
	};
}
