<script lang="ts">
	// PostMovo fork: what is bought and what it costs, on the brand's purple.
	// It stands beside the payment form and beside the review of a plan change.
	import type { Snippet } from 'svelte';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { m } from '#lib/paraglide/messages.js';
	import { planBillingLine, wholeNumber } from './billing.ts';
	import type { PlanOrder } from './checkout.ts';
	import { orderFeatures } from './plan-features.ts';
	import { hasTeam, paidPlans, planPrice, type BillingCycle } from './plans.ts';

	let {
		title,
		order,
		place,
		connected = 0,
		people = 0,
		locked = false,
		onCycle,
		onBack,
		brand,
		children
	}: {
		title: string;
		/** Nothing for one of Paddle's own payment links. */
		order: PlanOrder | null;
		/** In the plan dialog, or half of a page of its own. */
		place: 'dialog' | 'page';
		/** Channels connected now: a plan for fewer locks the newest. */
		connected?: number;
		/** People with access now: a plan for one keeps the account's owner. */
		people?: number;
		/** While money moves, the order stays as it is. */
		locked?: boolean;
		/** Offers monthly and yearly side by side. */
		onCycle?: (cycle: BillingCycle) => void;
		onBack?: () => void;
		brand?: Snippet;
		/** The amounts, below the price. */
		children?: Snippet;
	} = $props();

	const plan = $derived(paidPlans.find((candidate) => candidate.id === order?.plan));
	const price = $derived(order && plan ? planPrice(plan, order.cycle) : 0);
	const monthly = $derived(order?.cycle === 'yearly' ? Math.round(price / 12) : price);
	// What the plan has no room for, before it is paid.
	const losses = $derived.by(() => {
		if (!plan) return [];
		return [
			...(connected > plan.channels
				? [m.postmovo_plan_fewer_than_used({ used: connected, count: plan.channels })]
				: []),
			...(people > 1 && !hasTeam(plan.id) ? [m.postmovo_plan_one_person()] : [])
		];
	});
	const cycles = [
		{ value: 'monthly', label: m.postmovo_plan_monthly, note: undefined },
		{ value: 'yearly', label: m.postmovo_plan_yearly, note: m.postmovo_plan_save_months }
	] as const;
</script>

<section
	class={[
		'relative isolate min-w-0 bg-[linear-gradient(170deg,#7c3aed_0%,#612bd3_45%,#3b0f8f_100%)] text-white',
		place === 'dialog'
			? 'p-5 pb-6 sm:p-7'
			: 'px-5 pt-[calc(env(safe-area-inset-top)+1.25rem)] pb-8 sm:px-10 lg:flex lg:justify-end lg:px-16 lg:py-14'
	]}
	data-testid="subscribe-order"
>
	<!-- One soft light from the upper corner. -->
	<div
		class="pointer-events-none absolute inset-0 -z-10 bg-[radial-gradient(26rem_20rem_at_85%_-10%,rgb(255_255_255/0.22),transparent_70%)]"
		aria-hidden="true"
	></div>
	<div
		class={[
			'flex flex-col',
			place === 'dialog' ? 'md:sticky md:top-7' : 'mx-auto w-full max-w-md lg:mx-0'
		]}
	>
		{@render brand?.()}
		{#if onBack}
			<!-- Locked, not disabled: losing the focus would scroll the form away. -->
			<button
				type="button"
				class="-ms-2 inline-flex min-h-9 w-fit items-center gap-1 rounded-md px-2 text-sm font-medium text-white/80 transition-colors hover:text-white focus-visible:ring-2 focus-visible:ring-white focus-visible:outline-none aria-disabled:cursor-default aria-disabled:opacity-50 [@media(pointer:coarse)]:min-h-11"
				aria-disabled={locked}
				onclick={() => {
					if (!locked) onBack();
				}}
				data-testid="subscribe-back"
				><ThemeIcon role="chevron-left" class="size-4" />{m.common_back()}</button
			>
		{/if}
		<svelte:element
			this={place === 'page' ? 'h1' : 'p'}
			class={['text-base font-semibold', onBack || brand ? 'mt-4' : '']}>{title}</svelte:element
		>
		{#if order && plan}
			{#key monthly}
				<p
					class="mt-2 flex animate-in items-baseline gap-1.5 duration-300 fade-in-0 slide-in-from-bottom-2 motion-reduce:animate-none"
				>
					<span class="text-5xl font-bold tracking-tight tabular-nums">${wholeNumber(monthly)}</span
					>
					<span class="text-base text-white/75">{m.settings_price_per_month()}</span>
				</p>
			{/key}
			<p class="mt-2 text-sm text-white/75">
				{planBillingLine(plan.channels, order.cycle, price)}
			</p>
			{#if losses.length > 0}
				<div
					class="mt-4 grid gap-2 rounded-lg bg-white/12 px-3 py-2.5 text-[13px] leading-relaxed text-pretty"
					data-testid="subscribe-locks"
				>
					{#each losses as loss (loss)}<p>{loss}</p>{/each}
				</div>
			{/if}
			{#if onCycle}
				<div
					role="group"
					aria-label={m.checkout_billing_period()}
					class="mt-5 grid grid-cols-[2fr_3fr] gap-1 rounded-xl bg-white/12 p-1"
				>
					{#each cycles as option (option.value)}
						{@const chosen = order.cycle === option.value}
						<button
							type="button"
							aria-pressed={chosen}
							aria-disabled={locked}
							class={[
								'flex min-h-9 flex-wrap items-center justify-center gap-x-1.5 rounded-lg px-2 py-1 text-sm font-semibold transition-colors focus-visible:ring-2 focus-visible:ring-white focus-visible:outline-none aria-disabled:cursor-default [@media(pointer:coarse)]:min-h-11',
								chosen ? 'bg-white text-[#3b0f8f]' : 'text-white/85 hover:text-white'
							]}
							onclick={() => {
								if (!locked) onCycle(option.value);
							}}
							data-testid="subscribe-{option.value}"
						>
							{option.label()}
							{#if option.note}
								<span class={['text-xs font-medium', chosen ? 'text-[#612bd3]' : 'text-white/75']}
									>{option.note()}</span
								>
							{/if}
						</button>
					{/each}
				</div>
			{/if}
		{/if}
		{@render children?.()}
		{#if order}
			<ul
				class="mt-6 grid gap-2.5 border-t border-white/20 pt-5 text-sm text-white/90 max-md:hidden"
			>
				{#each orderFeatures(order.plan) as feature (feature)}
					<li class="flex items-start gap-2.5">
						<span
							class="mt-0.5 grid size-4 shrink-0 place-items-center rounded-full bg-white/20"
							aria-hidden="true"><ThemeIcon role="check" class="size-2.5" /></span
						>{feature()}
					</li>
				{/each}
			</ul>
		{/if}
	</div>
</section>
