<script lang="ts">
	// PostMovo fork: the payment page. The order is on one side, Paddle's
	// payment form on the other. Paddle's own payment links (an unpaid invoice
	// in an email) open here too, with ?_ptxn= and without signing in; Paddle
	// then opens the payment by itself.
	import { onDestroy } from 'svelte';
	import { mode } from 'mode-watcher';
	import type { Paddle, PaddleEventData } from '@paddle/paddle-js';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { Button } from '@openpost/ui/components/button';
	import { Skeleton } from '@openpost/ui/components/skeleton';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { resolveAppPath } from '#lib/app-path.ts';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import Logo from '#lib/components/Logo.svelte';
	import { errorStatus, toUserMessage } from '#lib/errors.ts';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import BrandName from '#lib/postmovo/brand-name.svelte';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { channelCount } from './billing.ts';
	import { confirmCheckout, loadPaddle, orderFromSearch, startCheckout } from './checkout.ts';
	import { planDialog } from './plan-dialog-state.svelte.ts';
	import { planName } from './plan-standing.svelte.ts';
	import { paidPlans, planPrice, rateLines } from './plans.ts';

	const FRAME = 'postmovo-paddle-frame';
	const CONFIRM_ATTEMPTS = 20;
	const CONFIRM_WAIT = 2000;

	const paymentLink = page.url.searchParams.has('_ptxn');
	const order = orderFromSearch(page.url.searchParams);
	const plan = paidPlans.find((candidate) => candidate.id === order?.plan);
	const name = order ? planName(order.plan) : '';
	const workspaceId = $derived(workspaceCtx.currentWorkspace?.id ?? '');

	let step = $state<'loading' | 'open' | 'confirming' | 'done' | 'failed' | 'closed'>('loading');
	let failure = $state('');
	let totals = $state.raw<{
		currency: string;
		subtotal: number;
		tax: number;
		total: number;
	} | null>(null);
	let transactionId = '';
	// Once the payment went through, trying again may only ask for the plan:
	// a new checkout would charge twice.
	let paid = false;
	let paddle: Paddle | null = null;
	let stopped = false;
	onDestroy(() => {
		stopped = true;
		paddle?.Checkout.close();
	});

	// What Paddle will charge replaces the list price as soon as it is known.
	const listPrice = order && plan ? planPrice(plan, order.channels, order.cycle) : 0;
	const money = (value: number) =>
		new Intl.NumberFormat(getLocaleTag(), {
			style: 'currency',
			currency: totals?.currency ?? 'USD'
		}).format(value);

	function onPaddleEvent(event: PaddleEventData) {
		if (stopped) return;
		if (event.data?.totals) {
			totals = {
				currency: event.data.currency_code,
				subtotal: event.data.totals.subtotal,
				tax: event.data.totals.tax,
				total: event.data.totals.total
			};
		}
		if (event.name === 'checkout.loaded') step = 'open';
		if (event.name === 'checkout.completed') void confirm();
		if (event.name === 'checkout.error' && step === 'loading') fail(null);
	}

	function fail(cause: unknown) {
		if (stopped) return;
		if (errorStatus(cause) === 501) {
			step = 'closed';
			return;
		}
		failure = toUserMessage(cause, m.checkout_load_failed());
		step = 'failed';
	}

	async function start(workspace: string) {
		step = 'loading';
		failure = '';
		try {
			paddle ??= await loadPaddle(FRAME, mode.current === 'dark', onPaddleEvent);
			if (paymentLink || !order || stopped) return;
			const checkout = await startCheckout(workspace, order);
			if (stopped) return;
			transactionId = checkout.transaction_id;
			paddle.Checkout.open({ transactionId, customer: { email: checkout.email } });
		} catch (cause) {
			fail(cause);
		}
	}

	async function confirm() {
		if (step === 'confirming' || step === 'done') return;
		paid = true;
		if (paymentLink) {
			step = 'done';
			return;
		}
		step = 'confirming';
		for (let attempt = 0; attempt < CONFIRM_ATTEMPTS && !stopped; attempt++) {
			try {
				if (await confirmCheckout(workspaceId, transactionId)) {
					step = 'done';
					return;
				}
			} catch {
				// Paid is paid: keep asking, the plan starts by itself in any case.
			}
			await new Promise((resolve) => setTimeout(resolve, CONFIRM_WAIT));
		}
		failure = m.checkout_confirmation_delayed();
		step = 'failed';
	}

	function retry() {
		void (paid ? confirm() : start(workspaceId));
	}

	let started = false;
	$effect(() => {
		if (started || (!paymentLink && !workspaceId)) return;
		started = true;
		if (!paymentLink && !order) {
			void changeOrder();
			return;
		}
		void start(workspaceId);
	});

	async function changeOrder() {
		await goto(resolveAppPath('/settings?tab=plans'));
		planDialog.show();
	}
</script>

<svelte:head><title>{m.postmovo_subscribe_title({ plan: name })}</title></svelte:head>

<main
	class="mx-auto flex min-h-dvh w-full max-w-5xl flex-col px-5 pt-[env(safe-area-inset-top)] pb-10 sm:px-8"
	data-testid="subscribe-page"
>
	<header class="flex min-h-11 items-center gap-2 py-4 pe-24 sm:py-5">
		<Logo width={28} height={28} decorative />
		<BrandName class="text-[1.0625rem] font-bold tracking-tight" />
	</header>

	{#if step === 'done'}
		<section class="mx-auto mt-[12vh] grid max-w-sm justify-items-center gap-4 text-center">
			<span class="grid size-14 place-items-center rounded-full bg-success/15" aria-hidden="true"
				><ThemeIcon role="check" class="size-7 text-success-foreground" /></span
			>
			<h1 class="text-2xl font-bold tracking-tight">
				{paymentLink
					? m.checkout_managed_success_heading()
					: m.postmovo_subscribe_done_title({ plan: name })}
			</h1>
			<p class="text-sm text-muted-foreground">
				{paymentLink || !order
					? m.checkout_managed_success_description()
					: m.postmovo_subscribe_done_body({ channels: channelCount(order.channels) })}
			</p>
			<Button
				variant="focal"
				class="min-h-11"
				href={resolveAppPath('/')}
				data-testid="subscribe-done">{m.postmovo_subscribe_done_action()}</Button
			>
		</section>
	{:else}
		{#if !paymentLink && step !== 'confirming'}
			<a
				href={resolveAppPath('/settings?tab=plans')}
				class="mt-2 inline-flex min-h-11 w-fit items-center gap-1.5 rounded-md text-sm text-muted-foreground hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
				><ThemeIcon role="arrow-left" class="size-4" />{m.common_back()}</a
			>
		{/if}
		<h1 class="mt-1 text-2xl font-bold tracking-tight">
			{paymentLink ? m.checkout_managed_heading() : m.postmovo_subscribe_title({ plan: name })}
		</h1>
		<div
			class={[
				'mt-6 grid items-start gap-6',
				order && !paymentLink ? 'lg:grid-cols-[20rem_minmax(0,1fr)] lg:gap-10' : ''
			]}
		>
			{#if order && plan && !paymentLink}
				<section
					class="rounded-2xl border bg-card p-5 lg:sticky lg:top-6"
					data-testid="subscribe-order"
				>
					<div class="flex items-start justify-between gap-3">
						<div>
							<h2 class="font-semibold">{m.postmovo_plan_named({ plan: name })}</h2>
							<p class="text-sm text-muted-foreground">{channelCount(order.channels)}</p>
						</div>
						{#if step !== 'confirming'}
							<Button
								variant="ghost"
								size="sm"
								class="[@media(pointer:coarse)]:min-h-11"
								onclick={changeOrder}>{m.purchase_choice_change()}</Button
							>
						{/if}
					</div>
					<dl class="mt-4 grid gap-2 border-t pt-4 text-sm">
						{#each rateLines(plan, order.channels, order.cycle) as line (line.price)}
							<div class="flex justify-between gap-4 text-muted-foreground">
								<dt class="tabular-nums">{line.channels} × ${line.price}</dt>
								<dd class="tabular-nums">{money(line.channels * line.price)}</dd>
							</div>
						{/each}
						{#if totals}
							<div class="flex justify-between gap-4">
								<dt>{m.postmovo_subscribe_subtotal()}</dt>
								<dd class="tabular-nums">{money(totals.subtotal)}</dd>
							</div>
							<div class="flex justify-between gap-4">
								<dt>{m.postmovo_subscribe_tax()}</dt>
								<dd class="tabular-nums">{money(totals.tax)}</dd>
							</div>
						{/if}
						<div class="mt-1 flex items-baseline justify-between gap-4 border-t pt-3">
							<dt class="font-medium">{m.postmovo_subscribe_total()}</dt>
							<dd class="text-xl font-semibold tabular-nums" data-testid="subscribe-total">
								{money(totals?.total ?? listPrice)}
							</dd>
						</div>
					</dl>
					<p class="mt-4 text-sm text-muted-foreground">
						{order.cycle === 'yearly'
							? m.postmovo_subscribe_yearly_note()
							: m.postmovo_subscribe_monthly_note()}
						{m.postmovo_subscribe_paddle()}
					</p>
				</section>
			{/if}
			<section class="min-w-0" aria-label={m.checkout_secure()}>
				{#if step === 'closed'}
					<InlineNotice tone="info" message={m.postmovo_plan_not_on_sale()} />
				{:else if step === 'failed'}
					<InlineNotice tone="error" message={failure}>
						{#snippet actions()}
							<Button variant="outline" size="sm" onclick={retry}>{m.common_retry()}</Button>
						{/snippet}
					</InlineNotice>
				{:else if step === 'confirming'}
					<InlineNotice tone="info" message={m.checkout_confirming_description()} />
				{:else if step === 'loading'}
					<div class="grid gap-3" role="status" aria-label={m.checkout_loading()}>
						<Skeleton class="h-12 rounded-lg" />
						<Skeleton class="h-12 rounded-lg" />
						<Skeleton class="h-56 rounded-lg" />
					</div>
				{/if}
				<div class={[FRAME, step === 'open' ? '' : 'h-0 overflow-hidden']}></div>
			</section>
		</div>
	{/if}
</main>
