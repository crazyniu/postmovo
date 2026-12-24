<script lang="ts">
	// PostMovo fork: a pack of X posts with a link. X takes far more for those
	// than for others, so they are paid for beside the plan: once, with the
	// plan's payment method.
	import { createQuery } from '@tanstack/svelte-query';
	import { Button } from '@openpost/ui/components/button';
	import * as Dialog from '@openpost/ui/components/dialog';
	import { Skeleton } from '@openpost/ui/components/skeleton';
	import { ProtectedIcon } from '@openpost/ui/themes/icons/index';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { errorStatus, toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { showToast } from '#lib/toast.ts';
	import { moneyFromSmallestUnit, wholeNumber } from './billing.ts';
	import { buyXLinks, xLinksCostQueryOptions } from './checkout.ts';
	import { planDialog } from './plan-dialog-state.svelte.ts';
	import { createPlanStanding } from './plan-standing.svelte.ts';
	import { X_LINK_PACK } from './plans.ts';

	let { workspaceId }: { workspaceId: string } = $props();
	const plan = createPlanStanding(() => workspaceId);
	const cost = createQuery(() => ({
		...xLinksCostQueryOptions(workspaceId),
		enabled: plan.canManage
	}));
	const amount = $derived(
		cost.data ? moneyFromSmallestUnit(cost.data.total, cost.data.currency) : ''
	);
	const count = wholeNumber(X_LINK_PACK.posts);
	const close = () => (planDialog.open = false);

	let buying = $state(false);
	// The money is taken, and the posts are not there yet.
	let late = $state(false);
	let refusal = $state('');
	const failure = $derived(
		refusal || (cost.error ? toUserMessage(cost.error, m.postmovo_plan_preview_failed()) : '')
	);

	async function buy() {
		if (buying) return;
		buying = true;
		refusal = '';
		try {
			if (await buyXLinks(workspaceId)) {
				planDialog.bought('x-links');
				showToast(m.postmovo_x_links_added({ count }), 'success');
				close();
			} else {
				late = true;
			}
		} catch (cause) {
			// Without the server's own answer the money may have been taken.
			refusal =
				(errorStatus(cause) ?? 500) < 500
					? toUserMessage(cause, m.postmovo_x_links_failed())
					: m.postmovo_x_links_uncertain();
		} finally {
			buying = false;
		}
	}
</script>

<Dialog.Root bind:open={planDialog.open}>
	<Dialog.Content
		aria-busy={buying}
		escapeKeydownBehavior={buying ? 'ignore' : 'close'}
		interactOutsideBehavior={buying ? 'ignore' : 'close'}
		showCloseButton={false}
		class="text-sm sm:max-w-md"
		data-testid="x-links-dialog"
	>
		<Dialog.Header>
			<Dialog.Title>{m.postmovo_x_links_title()}</Dialog.Title>
			<Dialog.Description>{m.postmovo_x_links_body({ count })}</Dialog.Description>
		</Dialog.Header>
		{#if late}
			<InlineNotice tone="info" message={m.postmovo_x_links_late()} />
			<Dialog.Footer>
				<Button variant="outline" class="w-full sm:w-auto" onclick={close}
					>{m.common_close()}</Button
				>
			</Dialog.Footer>
		{:else if plan.loaded && !plan.canManage}
			<InlineNotice tone="info" message={m.postmovo_x_links_admin()} />
			<Dialog.Footer>
				<Button variant="outline" class="w-full sm:w-auto" onclick={close}
					>{m.common_close()}</Button
				>
			</Dialog.Footer>
		{:else}
			{#if planDialog.waiting}
				<p class="font-medium" data-testid="x-links-waiting">{m.postmovo_x_links_waiting()}</p>
			{/if}
			<div class="grid gap-1 rounded-2xl border p-4">
				<div class="flex items-baseline justify-between gap-4">
					<span class="font-medium">{m.postmovo_x_links_pack({ count })}</span>
					{#if amount}
						<span class="text-2xl font-bold tabular-nums" data-testid="x-links-cost">{amount}</span>
					{:else if !failure}
						<Skeleton class="h-8 w-20" />
					{/if}
				</div>
				<p class="text-muted-foreground">{m.postmovo_x_links_once()}</p>
			</div>
			{#if failure}
				<InlineNotice tone="error" message={failure}>
					{#snippet actions()}
						{#if !amount}
							<Button variant="outline" size="sm" onclick={() => cost.refetch()}
								>{m.common_retry()}</Button
							>
						{/if}
					{/snippet}
				</InlineNotice>
			{/if}
			<Dialog.Footer>
				<Button variant="outline" class="w-full sm:w-auto" disabled={buying} onclick={close}
					>{m.common_cancel()}</Button
				>
				<Button
					variant="focal"
					class="w-full sm:w-auto"
					disabled={!amount || buying}
					onclick={buy}
					data-testid="x-links-buy"
				>
					{#if buying}<ProtectedIcon
							icon="loading"
							class="size-4 animate-spin motion-reduce:animate-none"
						/>{/if}
					{m.postmovo_x_links_pay({ amount: amount || '…' })}</Button
				>
			</Dialog.Footer>
		{/if}
	</Dialog.Content>
</Dialog.Root>
