<script lang="ts">
	// PostMovo fork: Buffer's "Change your plan" dialog. Its second step takes
	// the payment, or shows what changing a running subscription costs, so
	// buying never leaves the page the customer is on.
	import { onMount } from 'svelte';
	import * as Dialog from '@openpost/ui/components/dialog';
	import { m } from '#lib/paraglide/messages.js';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import PlanChangeReview from './plan-change-review.svelte';
	import { planDialog } from './plan-dialog-state.svelte.ts';
	import PlanPayment from './plan-payment.svelte';
	import { createPlanStanding, planName } from './plan-standing.svelte.ts';
	import PlansPanel from './plans-panel.svelte';
	import XLinksDialog from './x-links-dialog.svelte';

	const step = $derived(planDialog.step);
	const workspaceId = $derived(workspaceCtx.currentWorkspace?.id ?? '');
	const plan = createPlanStanding(() => workspaceId);
	const close = () => (planDialog.open = false);
	onMount(planDialog.attach);
</script>

{#if step.kind === 'x-links'}
	<XLinksDialog {workspaceId} />
{:else}
	<Dialog.Root bind:open={planDialog.open}>
		<!-- A click beside the dialog must not throw a half-filled payment away. -->
		<Dialog.Content
			mobileLayout="fullscreen"
			interactOutsideBehavior={step.kind === 'plans' ? 'close' : 'ignore'}
			class={step.kind === 'plans'
				? 'content-start gap-6 p-5 text-sm sm:max-w-5xl sm:p-7'
				: 'content-start gap-0 p-0 text-sm sm:max-w-4xl has-[[data-testid=subscribe-done]]:[&>[data-slot=dialog-close]]:text-white max-md:[&>[data-slot=dialog-close]]:text-white'}
			data-testid="plan-dialog"
		>
			{#if step.kind === 'plans'}
				<Dialog.Header class="sm:text-center">
					<Dialog.Title class="text-2xl! leading-8! font-bold! tracking-tight"
						>{plan.plan === 'none'
							? m.postmovo_plan_choose()
							: m.postmovo_plan_dialog_title()}</Dialog.Title
					>
				</Dialog.Header>
				<PlansPanel />
			{:else}
				<Dialog.Title class="sr-only"
					>{step.kind === 'pay'
						? m.postmovo_subscribe_title({ plan: planName(step.order.plan) })
						: m.postmovo_plan_review_title()}</Dialog.Title
				>
				{#if step.kind === 'pay'}
					<PlanPayment
						order={step.order}
						{workspaceId}
						place="dialog"
						onBack={planDialog.back}
						onDone={close}
					/>
				{:else}
					<PlanChangeReview
						{workspaceId}
						order={step.order}
						onBack={planDialog.back}
						onDone={close}
					/>
				{/if}
			{/if}
		</Dialog.Content>
	</Dialog.Root>
{/if}
