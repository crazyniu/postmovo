<script lang="ts">
	// PostMovo fork: the payment on a page of its own. Buying in the app happens
	// in the plan dialog; this page serves a link to an order (?plan=…) and
	// Paddle's payment links (?_ptxn=…), which open without signing in.
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { resolveAppPath } from '#lib/app-path.ts';
	import Logo from '#lib/components/Logo.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import PostmovoWordmark from '@openpost/ui/components/postmovo-wordmark.svelte';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { orderFromSearch } from './checkout.ts';
	import { planDialog } from './plan-dialog-state.svelte.ts';
	import PlanPayment from './plan-payment.svelte';
	import { planName } from './plan-standing.svelte.ts';

	const paymentLink = page.url.searchParams.has('_ptxn');
	const order = paymentLink ? null : orderFromSearch(page.url.searchParams);
	const workspaceId = $derived(workspaceCtx.currentWorkspace?.id ?? '');
	const ready = $derived(paymentLink || Boolean(order && workspaceId));

	async function showPlans() {
		await goto(resolveAppPath('/settings?tab=plans'));
		planDialog.show();
	}
	// An address without a plan has nothing to pay.
	$effect(() => {
		if (!paymentLink && !order && workspaceId) void showPlans();
	});
</script>

<svelte:head
	><title
		>{order
			? m.postmovo_subscribe_title({ plan: planName(order.plan) })
			: m.checkout_managed_heading()}</title
	></svelte:head
>

<main data-testid="subscribe-page">
	{#if ready}
		<PlanPayment
			{order}
			{workspaceId}
			place="page"
			onBack={paymentLink ? undefined : showPlans}
			onDone={() => void goto(resolveAppPath('/'))}
		>
			{#snippet brand()}
				<div class="mb-6 flex items-center gap-2 lg:mb-10">
					<Logo width={28} height={28} decorative class="rounded-lg ring-1 ring-white/30" />
					<PostmovoWordmark
						class="text-[1.0625rem] font-bold tracking-tight [&_.postmovo-wordmark-accent]:fill-white!"
					/>
				</div>
			{/snippet}
		</PlanPayment>
	{/if}
</main>
