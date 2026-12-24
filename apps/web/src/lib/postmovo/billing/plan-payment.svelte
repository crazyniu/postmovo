<script lang="ts">
	// PostMovo fork: paying for a plan, in the plan dialog or on a page of its
	// own. One half says what is bought, the other holds Paddle's payment form.
	// An organization's first plan starts with its free trial: Paddle keeps the
	// card and charges it when the trial ends.
	// Paddle's own payment links (an unpaid invoice in an email) open here too,
	// without an order and without signing in; Paddle then opens the payment by
	// itself.
	import { onDestroy, onMount, type Snippet } from 'svelte';
	import { mode } from 'mode-watcher';
	import type { Paddle, PaddleEventData } from '@paddle/paddle-js';
	import { captureTelemetryEvent } from '@openpost/telemetry';
	import { Button } from '@openpost/ui/components/button';
	import { Skeleton } from '@openpost/ui/components/skeleton';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { celebrateSchedule as celebrate } from '#lib/celebrate-schedule.ts';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { errorStatus, toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { channelCount, longDate, money } from './billing.ts';
	import {
		confirmCheckout,
		loadPaddle,
		openPaddle,
		startCheckout,
		type PlanOrder
	} from './checkout.ts';
	import { planDialog } from './plan-dialog-state.svelte.ts';
	import PlanOrderPanel from './plan-order-panel.svelte';
	import { createPlanStanding, planName } from './plan-standing.svelte.ts';
	import { paidPlans, planPrice, renewalDate, trialEnd, type BillingCycle } from './plans.ts';

	let {
		order,
		workspaceId,
		place,
		onBack,
		onDone,
		brand
	}: {
		order: PlanOrder | null;
		workspaceId: string;
		place: 'dialog' | 'page';
		/** Leaves with the order as it stands: the cycle may have been switched here. */
		onBack?: (order: PlanOrder) => void;
		onDone: () => void;
		brand?: Snippet;
	} = $props();

	const FRAME = 'postmovo-paddle-frame';
	const CONFIRM_ATTEMPTS = 20;
	const CONFIRM_WAIT = 2000;

	const standing = createPlanStanding(() => workspaceId);
	// The cycle can still be switched here; the plan is chosen.
	let cycle = $state<BillingCycle | undefined>();
	const current = $derived(order && { ...order, cycle: cycle ?? order.cycle });
	const plan = $derived(paidPlans.find((candidate) => candidate.id === order?.plan));
	// What the plan offers shows at once; the prepared payment then has the last word.
	let prepared = $state.raw<{ trial: boolean } | undefined>();
	const trial = $derived(Boolean(order) && (prepared?.trial ?? standing.trialAtCheckout));
	const title = $derived.by(() => {
		if (!order) return m.checkout_managed_heading();
		const name = planName(order.plan);
		return trial
			? m.postmovo_plan_trial_offer_title({ plan: name, days: standing.trialDays })
			: m.postmovo_subscribe_title({ plan: name });
	});

	let step = $state<'loading' | 'open' | 'confirming' | 'done' | 'failed' | 'closed'>('loading');
	// Between pressing Paddle's key and the bank's answer the order must not change.
	let paying = $state(false);
	const busy = $derived(paying || step === 'confirming');
	let failure = $state('');
	let totals = $state.raw<{
		currency: string;
		items: { id: string; name: string; quantity: number; amount: number }[];
		discount: number;
		tax: number;
		total: number;
		renewal: number;
	} | null>(null);
	let transactionId = '';
	// Once the payment went through, trying again may only ask for the plan:
	// a new checkout would charge twice.
	let paid = false;
	let paddle: Paddle | null = null;
	// Each start takes a number; an answer to an earlier one is dropped.
	let started = 0;
	onDestroy(() => {
		started = -1;
		paddle?.Checkout.close();
	});

	// What Paddle will charge replaces the list price as soon as it is known.
	const listPrice = $derived(current && plan ? planPrice(plan, current.cycle) : 0);
	const amount = (value: number) => money(value, totals?.currency ?? 'USD');
	const nextPayment = $derived.by(() => {
		if (!current) return '';
		const today = new Date();
		return longDate(
			trial ? trialEnd(today, standing.trialDays) : renewalDate(today, current.cycle)
		);
	});

	function onPaddleEvent(event: PaddleEventData) {
		if (started < 0) return;
		const data = event.data;
		if (data?.totals) {
			totals = {
				currency: data.currency_code,
				items: data.items.map((item) => ({
					id: item.price_id,
					name: item.product.name,
					quantity: item.quantity,
					amount: item.totals.subtotal
				})),
				discount: data.totals.discount,
				tax: data.totals.tax,
				total: data.totals.total,
				renewal: data.recurring_totals?.total ?? data.totals.total
			};
		}
		if (event.name === 'checkout.loaded') step = 'open';
		if (event.name === 'checkout.payment.initiated') paying = true;
		if (event.name === 'checkout.payment.failed' || event.name === 'checkout.payment.error') {
			paying = false;
		}
		if (event.name === 'checkout.completed') void confirm();
		if (event.name === 'checkout.error' && step === 'loading') fail(null);
	}

	function fail(cause: unknown) {
		if (errorStatus(cause) === 501) {
			step = 'closed';
			return;
		}
		failure = toUserMessage(cause, m.checkout_load_failed());
		step = 'failed';
	}

	async function start() {
		const mine = ++started;
		step = 'loading';
		paying = false;
		failure = '';
		totals = null;
		const dark = mode.current === 'dark';
		try {
			paddle ??= await loadPaddle(FRAME, dark, onPaddleEvent);
			if (!current || mine !== started) return;
			paddle.Checkout.close();
			const checkout = await startCheckout(workspaceId, current);
			if (mine !== started) return;
			// Another cycle or another try is still the same purchase.
			if (!transactionId) {
				captureTelemetryEvent('checkout opened', {
					plan_id: current.plan,
					billing_period: current.cycle
				});
			}
			transactionId = checkout.transaction_id;
			prepared = checkout;
			openPaddle(paddle, { frame: FRAME, dark, transactionId, email: checkout.email });
		} catch (cause) {
			if (mine === started) fail(cause);
		}
	}
	onMount(start);

	async function confirm() {
		if (step === 'confirming' || step === 'done') return;
		paid = true;
		if (!order) {
			step = 'done';
			return;
		}
		step = 'confirming';
		// Goes on when the dialog is closed meanwhile: the plan then shows by itself,
		// and what waited for it goes out.
		planDialog.confirming = true;
		const running = await planRuns();
		planDialog.confirming = false;
		if (running) {
			step = 'done';
			if (started >= 0) void celebrate();
			return;
		}
		failure = m.checkout_confirmation_delayed();
		step = 'failed';
	}

	async function planRuns(): Promise<boolean> {
		for (let attempt = 0; attempt < CONFIRM_ATTEMPTS; attempt++) {
			try {
				if (await confirmCheckout(workspaceId, transactionId)) return true;
			} catch {
				// Paid is paid: keep asking, the plan starts by itself in any case.
			}
			await new Promise((resolve) => setTimeout(resolve, CONFIRM_WAIT));
		}
		return false;
	}

	// The plan that runs. It is not the one ordered here when another tab or
	// another person paid first.
	const running = $derived(standing.offer ?? plan);
	$effect(() => {
		// Paying here as well would buy a second plan.
		if (step !== 'open' || paying || !order || !standing.subscribed) return;
		paddle?.Checkout.close();
		step = 'done';
		planDialog.bought('plans');
	});

	function switchCycle(next: BillingCycle) {
		if (next === current?.cycle || paid) return;
		cycle = next;
		void start();
	}
</script>

{#if step === 'done'}
	<section
		class={[
			'relative isolate grid place-content-center justify-items-center gap-3 bg-[linear-gradient(170deg,#7c3aed_0%,#612bd3_45%,#3b0f8f_100%)] px-6 py-14 text-center text-white',
			place === 'dialog' ? 'min-h-dvh sm:min-h-[30rem]' : 'min-h-dvh'
		]}
		data-testid="subscribe-done"
	>
		<div
			class="pointer-events-none absolute inset-0 -z-10 bg-[radial-gradient(30rem_22rem_at_50%_0%,rgb(255_255_255/0.22),transparent_70%)]"
			aria-hidden="true"
		></div>
		<svg class="size-20" viewBox="0 0 80 80" fill="none" aria-hidden="true">
			<circle class="ring" cx="40" cy="40" r="36" stroke="currentColor" stroke-width="4" />
			<path
				class="tick"
				d="m25 41 11 11 20-23"
				stroke="currentColor"
				stroke-width="5"
				stroke-linecap="round"
				stroke-linejoin="round"
			/>
		</svg>
		<svelte:element
			this={place === 'page' ? 'h1' : 'h2'}
			class="mt-3 text-3xl font-bold tracking-tight"
			>{order
				? m.postmovo_subscribe_done_title({ plan: planName(running?.id ?? order.plan) })
				: m.checkout_managed_success_heading()}</svelte:element
		>
		<p class="max-w-sm text-[15px] text-balance text-white/80">
			{#if !running || !order}
				{m.checkout_managed_success_description()}
			{:else if standing.trialActive}
				{m.postmovo_subscribe_trial_done({
					channels: channelCount(running.channels),
					date: longDate(standing.trialEndsAt) || nextPayment
				})}
			{:else}
				{m.postmovo_subscribe_done_body({ channels: channelCount(running.channels) })}
			{/if}
		</p>
		<button
			type="button"
			class="mt-4 inline-flex min-h-11 items-center rounded-lg bg-white px-6 text-sm font-semibold text-[#3b0f8f] transition-colors hover:bg-white/90 focus-visible:ring-2 focus-visible:ring-white focus-visible:ring-offset-2 focus-visible:ring-offset-[#612bd3] focus-visible:outline-none"
			onclick={onDone}
			{@attach (node) => node.focus()}
			data-testid="subscribe-finish"
			>{place === 'dialog' ? m.common_done() : m.postmovo_subscribe_done_action()}</button
		>
	</section>
{:else}
	<div
		class={[
			'grid min-w-0',
			place === 'dialog'
				? 'md:grid-cols-[21.5rem_minmax(0,1fr)]'
				: 'min-h-dvh content-start lg:grid-cols-2 lg:content-stretch'
		]}
		data-testid="plan-payment"
	>
		<PlanOrderPanel
			{title}
			order={current}
			{place}
			{brand}
			connected={standing.usedChannels}
			people={standing.members}
			locked={busy}
			onCycle={switchCycle}
			onBack={current && onBack ? () => onBack(current) : undefined}
		>
			{#if totals || current}
				<dl class="mt-6 grid gap-2.5 border-t border-white/20 pt-5 text-sm text-white/80">
					{#if !trial}
						{#if plan}
							<div class="flex justify-between gap-4">
								<dt>{m.postmovo_plan_named({ plan: planName(plan.id) })}</dt>
								<dd class="tabular-nums">{amount(listPrice)}</dd>
							</div>
						{:else if totals}
							{#each totals.items as item (item.id)}
								<div class="flex justify-between gap-4">
									<dt class="tabular-nums">{item.name} × {item.quantity}</dt>
									<dd class="tabular-nums">{amount(item.amount)}</dd>
								</div>
							{/each}
						{/if}
						{#if totals}
							{#if totals.discount > 0}
								<div class="flex justify-between gap-4">
									<dt>{m.postmovo_subscribe_discount()}</dt>
									<dd class="tabular-nums">{amount(-totals.discount)}</dd>
								</div>
							{/if}
							<div class="flex justify-between gap-4">
								<dt>{m.postmovo_subscribe_tax()}</dt>
								<dd class="tabular-nums">{amount(totals.tax)}</dd>
							</div>
						{/if}
					{/if}
					<div class="mt-1 flex items-baseline justify-between gap-4 text-white">
						<dt class="text-base font-semibold">{m.postmovo_subscribe_total()}</dt>
						<dd class="text-2xl font-bold tabular-nums" data-testid="subscribe-total">
							{amount(totals?.total ?? (trial ? 0 : listPrice))}
						</dd>
					</div>
					{#if trial}
						<div class="flex justify-between gap-4">
							<dt>{m.postmovo_subscribe_first_payment({ date: nextPayment })}</dt>
							<dd class="tabular-nums" data-testid="subscribe-first-payment">
								{amount(totals?.renewal ?? listPrice)}
							</dd>
						</div>
					{/if}
				</dl>
			{/if}
			{#if current}
				<p class="mt-3 text-[13px] leading-relaxed text-pretty text-white/75">
					{trial
						? m.postmovo_subscribe_trial_note()
						: m.postmovo_subscribe_renews({
								date: nextPayment,
								amount: amount(totals?.renewal ?? listPrice)
							})}
				</p>
			{/if}
		</PlanOrderPanel>
		<section
			class={[
				'min-w-0 bg-background text-foreground',
				place === 'dialog' ? 'p-5 sm:p-7' : 'px-5 pt-8 pb-10 sm:px-10 lg:px-16 lg:py-14'
			]}
			aria-label={m.checkout_secure()}
		>
			<div class={place === 'dialog' ? '' : 'mx-auto w-full max-w-lg lg:mx-0'}>
				<h2 class="flex items-center gap-2 text-lg font-semibold tracking-tight">
					<ThemeIcon role="lock" class="size-4.5 text-primary" />{m.checkout_secure()}
				</h2>
				<p class="mt-1 text-[13px] text-muted-foreground">{m.postmovo_subscribe_paddle()}</p>
				<div class="mt-5">
					{#if step === 'closed'}
						<InlineNotice tone="info" message={m.postmovo_plan_not_on_sale()} />
					{:else if step === 'failed'}
						<InlineNotice tone="error" message={failure}>
							{#snippet actions()}
								<Button
									variant="outline"
									size="sm"
									onclick={() => void (paid ? confirm() : start())}>{m.common_retry()}</Button
								>
							{/snippet}
						</InlineNotice>
					{:else if step === 'confirming'}
						<InlineNotice tone="info" message={m.checkout_confirming_description()} />
					{:else if step === 'loading'}
						<!-- As tall as the form, so that nothing jumps when it arrives. -->
						<div
							class="grid min-h-[44rem] content-start gap-3"
							role="status"
							aria-label={m.checkout_loading()}
						>
							<div class="grid grid-cols-2 gap-3">
								<Skeleton class="h-16 rounded-lg" /><Skeleton class="h-16 rounded-lg" />
							</div>
							<Skeleton class="mt-5 h-4 w-28 rounded" />
							<Skeleton class="h-10 rounded-lg" />
							<Skeleton class="mt-5 h-4 w-28 rounded" />
							<Skeleton class="h-20 rounded-lg" />
							<Skeleton class="mt-5 h-4 w-20 rounded" />
							<Skeleton class="h-10 rounded-lg" />
							<Skeleton class="mt-28 h-11 rounded-lg" />
						</div>
					{/if}
					<!-- Paddle keeps ten pixels free around its form: pulled out, its fields line up. -->
					<div class={[FRAME, '-mx-2.5', step === 'open' ? '' : 'h-0 overflow-hidden']}></div>
				</div>
			</div>
		</section>
	</div>
{/if}

<style>
	/* The check of a finished payment draws itself once. */
	.ring {
		stroke-dasharray: 227;
		transform: rotate(-90deg);
		transform-origin: center;
		animation: draw-ring 0.6s cubic-bezier(0.65, 0, 0.35, 1) both;
	}
	.tick {
		stroke-dasharray: 48;
		animation: draw-tick 0.35s 0.5s cubic-bezier(0.65, 0, 0.35, 1) both;
	}
	@keyframes draw-ring {
		from {
			stroke-dashoffset: 227;
		}
	}
	@keyframes draw-tick {
		from {
			stroke-dashoffset: 48;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.ring,
		.tick {
			animation: none;
		}
	}
</style>
