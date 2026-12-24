<script lang="ts">
	// PostMovo fork: teammates come with the Team and Agency plans. On the others
	// the Team page says so, and `locked` keeps back its Invite button, which
	// would only lead to a refusal.
	import { m } from '#lib/paraglide/messages.js';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import PaidFeatureNotice from '../billing/paid-feature-notice.svelte';
	import { createPlanStanding } from '../billing/plan-standing.svelte.ts';
	import { hasTeam } from '../billing/plans.ts';

	let { locked = $bindable(true) }: { locked?: boolean } = $props();

	const plan = createPlanStanding(() => workspaceCtx.currentWorkspace?.id ?? '');
	const needsTeam = $derived(plan.enabled && !hasTeam(plan.plan));
	$effect(() => {
		locked = needsTeam || !(plan.loaded || plan.failed);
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
