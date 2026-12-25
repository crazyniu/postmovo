<script lang="ts">
	// PostMovo fork: pays for a pack of X posts with a link in Paddle's form, for
	// a plan bought in the phone app. Its store holds the card, so there is none
	// here to charge.
	import { onDestroy, onMount } from 'svelte';
	import { mode } from 'mode-watcher';
	import type { Paddle, PaddleEventData } from '@paddle/paddle-js';
	import { Button } from '@openpost/ui/components/button';
	import * as Dialog from '@openpost/ui/components/dialog';
	import { Skeleton } from '@openpost/ui/components/skeleton';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { money, wholeNumber } from './billing.ts';
	import {
		confirmXLinksCheckout,
		loadPaddle,
		openPaddle,
		startXLinksCheckout
	} from './checkout.ts';
	import CostLine from './cost-line.svelte';
	import { planDialog } from './plan-dialog-state.svelte.ts';
	import { xLinksLeft } from './plan-standing.svelte.ts';
	import { X_LINK_PACK } from './plans.ts';

	interface Props {
		workspaceId: string;
		/** From pressing Paddle's key until the bank and the server have answered. */
		paying: boolean;
		onpaid: () => void;
		/** The money is taken, and the posts are not there yet. */
		onlate: () => void;
		oncancel: () => void;
	}
	let { workspaceId, paying = $bindable(), onpaid, onlate, oncancel }: Props = $props();

	const FRAME = 'postmovo-paddle-frame';
	const CONFIRM_ATTEMPTS = 20;
	const CONFIRM_WAIT = 2000;

	let step = $state<'loading' | 'open' | 'confirming' | 'failed'>('loading');
	let failure = $state('');
	let amount = $state('');
	let transactionId = '';
	let before = 0;
	let paddle: Paddle | null = null;
	let active = true;
	onDestroy(() => {
		active = false;
		paddle?.Checkout.close();
	});

	function onPaddleEvent({ name, data }: PaddleEventData) {
		if (!active) return;
		if (data?.totals) amount = money(data.totals.total, data.currency_code);
		if (name === 'checkout.loaded') step = 'open';
		if (name === 'checkout.payment.initiated') paying = true;
		if (name === 'checkout.payment.failed' || name === 'checkout.payment.error') paying = false;
		if (name === 'checkout.completed') void confirm();
		if (name === 'checkout.error' && step === 'loading') fail(null);
	}

	function fail(cause: unknown) {
		failure = toUserMessage(cause, m.checkout_load_failed());
		step = 'failed';
	}

	async function start() {
		step = 'loading';
		failure = '';
		const dark = mode.current === 'dark';
		before = xLinksLeft(workspaceId);
		try {
			paddle ??= await loadPaddle(FRAME, dark, onPaddleEvent);
			const checkout = await startXLinksCheckout(workspaceId);
			if (!active) return;
			transactionId = checkout.transaction_id;
			openPaddle(paddle, { frame: FRAME, dark, transactionId, email: checkout.email });
		} catch (cause) {
			if (active) fail(cause);
		}
	}
	onMount(start);

	async function confirm() {
		if (step === 'confirming') return;
		step = 'confirming';
		paying = true;
		planDialog.confirming = true;
		const added = await linksAdded();
		planDialog.confirming = false;
		paying = false;
		if (added) onpaid();
		else onlate();
	}

	async function linksAdded(): Promise<boolean> {
		for (let attempt = 0; attempt < CONFIRM_ATTEMPTS; attempt++) {
			try {
				if (await confirmXLinksCheckout(workspaceId, transactionId, before)) return true;
			} catch {
				// Paid is paid: keep asking, the posts come by themselves in any case.
			}
			await new Promise((resolve) => setTimeout(resolve, CONFIRM_WAIT));
		}
		return false;
	}
</script>

<CostLine
	item={m.postmovo_x_links_pack({ count: wholeNumber(X_LINK_PACK.posts) })}
	note={m.postmovo_x_links_once_here()}
	{amount}
	loading={step === 'loading'}
	testId="x-links"
/>
{#if step === 'failed'}
	<InlineNotice tone="error" message={failure}>
		{#snippet actions()}
			<Button variant="outline" onclick={() => void start()}>{m.common_retry()}</Button>
		{/snippet}
	</InlineNotice>
{:else if step === 'confirming'}
	<InlineNotice tone="info" message={m.postmovo_x_links_confirming()} />
{:else if step === 'loading'}
	<div class="grid gap-3" role="status" aria-label={m.checkout_loading()}>
		<Skeleton class="h-10 rounded-lg" />
		<Skeleton class="h-20 rounded-lg" />
		<Skeleton class="h-10 rounded-lg" />
		<Skeleton class="h-11 rounded-lg" />
	</div>
{/if}
<!-- Paddle keeps ten pixels free around its form: pulled out, its fields line up. -->
<div class={[FRAME, '-mx-2.5', step === 'open' ? '' : 'h-0 overflow-hidden']}></div>
{#if step !== 'confirming'}
	<Dialog.Footer>
		<Button variant="outline" class="w-full sm:w-auto" disabled={paying} onclick={oncancel}
			>{m.common_cancel()}</Button
		>
	</Dialog.Footer>
{/if}
