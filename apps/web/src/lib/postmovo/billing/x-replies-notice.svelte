<script lang="ts">
	// PostMovo fork: X bills every reply that is read there, so a plan holds a
	// number of them. The Inbox says so once they are used up.
	import { Button } from '@openpost/ui/components/button';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { longDate } from './billing.ts';
	import { planDialog } from './plan-dialog-state.svelte.ts';
	import { createPlanStanding } from './plan-standing.svelte.ts';
	import StartPlanDialog from './start-plan-dialog.svelte';

	let { workspaceId }: { workspaceId: string } = $props();

	const plan = createPlanStanding(() => workspaceId);
	const x = $derived(plan.xPosts);
	const largerPlan = $derived(plan.canManage && !plan.trialActive && plan.plan !== 'agency');
	let starting = $state(false);
</script>

{#snippet change()}
	<Button variant="outline" size="sm" onclick={() => planDialog.show()}
		>{m.settings_instance_change_plan()}</Button
	>
{/snippet}
{#snippet start()}
	<Button variant="outline" size="sm" onclick={() => (starting = true)}
		>{m.postmovo_plan_pay_now()}</Button
	>
{/snippet}

{#if x && x.replies_read >= x.replies_limit}
	<InlineNotice
		tone="warning"
		message={x.renews_at
			? m.postmovo_x_replies_month({ date: longDate(x.renews_at) })
			: m.postmovo_x_replies_trial()}
		actions={plan.canStart ? start : largerPlan ? change : undefined}
	/>
{/if}
{#if plan.canStart}<StartPlanDialog bind:open={starting} {workspaceId} />{/if}
