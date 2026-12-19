<script lang="ts">
	// PostMovo fork: a sent post's views, likes, comments and engagement rate,
	// under the post in Publish and in its calendar preview.
	import type { Snippet } from 'svelte';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { engagementRate, type PostNumbers } from './post-numbers.ts';

	let { numbers, end }: { numbers: PostNumbers; end?: Snippet } = $props();

	const count = new Intl.NumberFormat(getLocaleTag(), { notation: 'compact' });
	const percent = new Intl.NumberFormat(getLocaleTag(), {
		style: 'percent',
		maximumFractionDigits: 1
	});
	const rate = $derived(engagementRate(numbers));
	const stats = $derived([
		{
			label: m.analytics_views(),
			value: numbers.views === undefined ? '–' : count.format(numbers.views)
		},
		{
			label: m.analytics_likes(),
			value: numbers.likes === undefined ? '–' : count.format(numbers.likes)
		},
		{
			label: m.common_comments(),
			value: numbers.comments === undefined ? '–' : count.format(numbers.comments)
		},
		{ label: m.analytics_engagement_rate(), value: rate === undefined ? '–' : percent.format(rate) }
	]);
</script>

<div class="flex items-center border-t" data-testid="post-stats">
	<dl class="grid min-w-0 flex-1 grid-cols-2 sm:grid-cols-4">
		{#each stats as stat (stat.label)}
			<div class="min-w-0 px-4 py-2.5">
				<dt class="truncate text-xs text-muted-foreground">{stat.label}</dt>
				<dd class="text-base font-semibold tabular-nums">{stat.value}</dd>
			</div>
		{/each}
	</dl>
	{#if end}<div class="shrink-0 pe-3">{@render end()}</div>{/if}
</div>
