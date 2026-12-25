<script lang="ts">
	// PostMovo fork: a pack of X posts with a link. X takes far more for those
	// than for others, so they are paid for beside the plan: once, with the
	// plan's payment method, or here when a phone's store holds that.
	import { createQuery } from '@tanstack/svelte-query';
	import { Button } from '@openpost/ui/components/button';
	import * as Dialog from '@openpost/ui/components/dialog';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { showToast } from '#lib/toast.ts';
	import { wholeNumber } from './billing.ts';
	import { buyXLinks, xLinksCostQueryOptions } from './checkout.ts';
	import PayForm from './pay-form.svelte';
	import { planDialog } from './plan-dialog-state.svelte.ts';
	import { createPlanStanding } from './plan-standing.svelte.ts';
	import { X_LINK_PACK } from './plans.ts';
	import XLinksCheckout from './x-links-checkout.svelte';

	let { workspaceId }: { workspaceId: string } = $props();
	const plan = createPlanStanding(() => workspaceId);
	const cost = createQuery(() => ({
		...xLinksCostQueryOptions(workspaceId),
		enabled: plan.canManage && !plan.phoneStore
	}));
	const count = wholeNumber(X_LINK_PACK.posts);
	const close = () => (planDialog.open = false);

	let paying = $state(false);
	// The money is taken, and the posts are not there yet.
	let late = $state(false);

	async function buy() {
		if (await buyXLinks(workspaceId)) added();
		else late = true;
	}

	function added() {
		planDialog.bought('x-links');
		showToast(m.postmovo_x_links_added({ count }), 'success');
		close();
	}
</script>

{#snippet nothingToPay(message: string)}
	<InlineNotice tone="info" {message} />
	<Dialog.Footer>
		<Button variant="outline" class="w-full sm:w-auto" onclick={close}>{m.common_close()}</Button>
	</Dialog.Footer>
{/snippet}

<Dialog.Root bind:open={planDialog.open}>
	<Dialog.Content
		aria-busy={paying}
		escapeKeydownBehavior={paying ? 'ignore' : 'close'}
		interactOutsideBehavior={paying ? 'ignore' : 'close'}
		showCloseButton={false}
		class="text-sm sm:max-w-md"
		data-testid="x-links-dialog"
	>
		<Dialog.Header>
			<Dialog.Title>{m.postmovo_x_links_title()}</Dialog.Title>
			<Dialog.Description>{m.postmovo_x_links_body({ count })}</Dialog.Description>
		</Dialog.Header>
		{#if late}
			{@render nothingToPay(m.postmovo_x_links_late())}
		{:else if plan.loaded && !plan.canManage}
			{@render nothingToPay(m.postmovo_x_links_admin())}
		{:else}
			{#if planDialog.waiting}
				<p class="font-medium" data-testid="x-links-waiting">{m.postmovo_x_links_waiting()}</p>
			{/if}
			{#if plan.phoneStore}
				<XLinksCheckout
					{workspaceId}
					bind:paying
					onpaid={added}
					onlate={() => (late = true)}
					oncancel={close}
				/>
			{:else}
				<PayForm
					item={m.postmovo_x_links_pack({ count })}
					note={m.postmovo_x_links_once()}
					{cost}
					refused={m.postmovo_x_links_failed()}
					bind:paying
					onpay={buy}
					oncancel={close}
					testId="x-links"
				/>
			{/if}
		{/if}
	</Dialog.Content>
</Dialog.Root>
