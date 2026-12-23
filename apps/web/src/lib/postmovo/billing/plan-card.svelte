<script lang="ts">
	// PostMovo fork: one plan on offer. The featured one stands on the brand's
	// purple, as on the pricing page of the site.
	import type { Snippet } from 'svelte';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { wholePrice } from './billing.ts';

	let {
		name,
		price,
		unit,
		line,
		badge,
		featured = false,
		lead,
		features,
		action,
		testid
	}: {
		name: string;
		/** US dollars. */
		price: number;
		unit: string;
		line: string;
		badge?: string;
		featured?: boolean;
		/** What the list builds on, such as "Everything in Free, plus:". */
		lead?: string;
		features: readonly (() => string)[];
		action: Snippet;
		testid: string;
	} = $props();
</script>

<section
	class={[
		'relative isolate flex min-w-0 flex-col overflow-hidden rounded-2xl p-5 sm:p-6',
		featured
			? 'bg-[linear-gradient(170deg,#7c3aed_0%,#612bd3_45%,#3b0f8f_100%)] text-white'
			: 'bg-card text-card-foreground ring-1 ring-border ring-inset'
	]}
	data-testid={testid}
>
	{#if featured}
		<div
			class="pointer-events-none absolute inset-0 -z-10 bg-[radial-gradient(20rem_16rem_at_90%_-10%,rgb(255_255_255/0.22),transparent_70%)]"
			aria-hidden="true"
		></div>
	{/if}
	<div class="flex min-h-7 items-center justify-between gap-3">
		<h3 class="text-lg font-semibold tracking-tight">{name}</h3>
		{#if badge}
			<span
				class={[
					'rounded-full px-2.5 py-1 text-xs font-semibold',
					featured ? 'bg-white text-[#3b0f8f]' : 'bg-primary/10 text-primary'
				]}>{badge}</span
			>
		{/if}
	</div>
	{#key price}
		<p
			class="mt-4 flex animate-in items-baseline gap-1.5 duration-300 fade-in-0 slide-in-from-bottom-2 motion-reduce:animate-none"
		>
			<span
				class="text-[2.75rem] leading-none font-bold tracking-tight tabular-nums"
				data-testid="{testid}-price">${wholePrice(price)}</span
			>
			<span class={['text-sm', featured ? 'text-white/75' : 'text-muted-foreground']}>{unit}</span>
		</p>
	{/key}
	<p class={['mt-2.5 text-sm lg:min-h-10', featured ? 'text-white/75' : 'text-muted-foreground']}>
		{line}
	</p>
	<!-- Beside plans with a key an empty row keeps the lists level. -->
	<div class="mt-3 flex items-center empty:hidden lg:min-h-10 lg:empty:flex">
		{@render action()}
	</div>
	<ul class="mt-6 grid gap-2.5 text-sm">
		{#if lead}<li class="text-[13px] font-semibold">{lead}</li>{/if}
		{#each features as feature (feature)}
			<li class={['flex items-start gap-2.5', featured && 'text-white/90']}>
				<span
					class={[
						'mt-0.5 grid size-4 shrink-0 place-items-center rounded-full',
						featured ? 'bg-white/20 text-white' : 'bg-primary/10 text-primary'
					]}
					aria-hidden="true"><ThemeIcon role="check" class="size-2.5" /></span
				>{feature()}
			</li>
		{/each}
	</ul>
</section>
