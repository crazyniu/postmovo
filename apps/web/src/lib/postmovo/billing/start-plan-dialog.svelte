<script lang="ts">
	// PostMovo fork: ends the free trial early. The first month or year is charged
	// at once, and the plan's own numbers of X posts and replies begin.
	import { createQuery } from '@tanstack/svelte-query';
	import * as Dialog from '@openpost/ui/components/dialog';
	import { m } from '#lib/paraglide/messages.js';
	import { showToast } from '#lib/toast.ts';
	import { startCostQueryOptions, startPlan } from './checkout.ts';
	import PayForm from './pay-form.svelte';
	import { createPlanStanding, planName } from './plan-standing.svelte.ts';

	let { open = $bindable(), workspaceId }: { open: boolean; workspaceId: string } = $props();

	const plan = createPlanStanding(() => workspaceId);
	const cost = createQuery(() => ({ ...startCostQueryOptions(workspaceId), enabled: open }));
	let paying = $state(false);

	async function start() {
		await startPlan(workspaceId);
		showToast(m.postmovo_subscribe_done_title({ plan: planName(plan.plan) }), 'success');
		open = false;
	}
</script>

<Dialog.Root bind:open>
	<Dialog.Content
		aria-busy={paying}
		escapeKeydownBehavior={paying ? 'ignore' : 'close'}
		interactOutsideBehavior={paying ? 'ignore' : 'close'}
		showCloseButton={false}
		class="text-sm sm:max-w-md"
		data-testid="start-plan-dialog"
	>
		<Dialog.Header>
			<Dialog.Title>{m.postmovo_plan_start_title()}</Dialog.Title>
			<Dialog.Description>{m.postmovo_plan_start_body()}</Dialog.Description>
		</Dialog.Header>
		<PayForm
			item={m.postmovo_plan_named({ plan: planName(plan.plan) })}
			note={plan.cycle === 'yearly'
				? m.postmovo_plan_start_yearly()
				: m.postmovo_plan_start_monthly()}
			{cost}
			refused={m.postmovo_plan_change_failed()}
			bind:paying
			onpay={start}
			oncancel={() => (open = false)}
			testId="start-plan"
		/>
	</Dialog.Content>
</Dialog.Root>
