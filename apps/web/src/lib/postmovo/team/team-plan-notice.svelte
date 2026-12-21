<script lang="ts">
	// PostMovo fork: as Buffer, teammates come with the Team plan. On Free and
	// Essentials the Team page says so, and `locked` lets its Invite button
	// open the plans instead of a form the server would refuse.
	import { m } from '#lib/paraglide/messages.js';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import PaidFeatureNotice from '../billing/paid-feature-notice.svelte';
	import { createPlanStanding } from '../billing/plan-standing.svelte.ts';

	let { locked = $bindable(false) }: { locked?: boolean } = $props();

	const plan = createPlanStanding(() => workspaceCtx.currentWorkspace?.id ?? '');
	const needsTeam = $derived(plan.enabled && plan.plan !== 'team');
	$effect(() => {
		locked = needsTeam;
	});
</script>

{#if needsTeam}
	<PaidFeatureNotice
		title={m.postmovo_paid_team_title()}
		body={m.postmovo_paid_team_body()}
		trialAvailable={plan.trialAvailable}
		canManage={plan.canManage}
	/>
{/if}
