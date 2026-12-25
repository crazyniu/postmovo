<script lang="ts">
	// PostMovo fork: a sent post's numbers in its details: how often it was seen,
	// with the curve since it went out, then everything else its networks report.
	import { Button } from '@openpost/ui/components/button';
	import { AreaChart } from '@openpost/ui/components/charts';
	import { Skeleton } from '@openpost/ui/components/skeleton';
	import { Tip } from '@openpost/ui/components/tooltip';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { formatActivityTime, formatFullTimestamp } from '#lib/relative-time.ts';
	import type { MissingNumbers } from './missing-numbers.ts';
	import { formatShare, numberLabel, numberLabels } from './number-labels.ts';
	import NumberValue from './number-value.svelte';
	import NumbersNote from './numbers-note.svelte';
	import type { PostAnalytics } from './post-analytics.svelte.ts';
	import { detailKeys, engagementRate, reportedKeys, type NumberKey } from './post-numbers.ts';

	let {
		analytics,
		missing = null,
		accountId = '',
		commentsHref,
		onleave,
		canRefresh = false,
		headingLevel = 3
	}: {
		analytics: PostAnalytics;
		/** Of a post on one channel: why it has no numbers there. */
		missing?: MissingNumbers | null;
		accountId?: string;
		commentsHref?: string;
		onleave?: () => void;
		canRefresh?: boolean;
		headingLevel?: 2 | 3;
	} = $props();

	const uid = $props.id();
	const chartHeight = 132;
	const totals = $derived(analytics.totals);
	const growth = $derived(analytics.growth);
	const others = $derived(reportedKeys(totals, detailKeys));
	const rate = $derived(engagementRate(totals));
	// Two days make a line, not a curve.
	const charted = $derived(
		totals.seen !== undefined && (growth.length > 2 || analytics.growthLoading)
	);
	const tiles = $derived<NumberKey[]>([
		...(totals.seen === undefined || charted ? [] : ['seen' as const]),
		...others
	]);
	const any = $derived(totals.seen !== undefined || others.length > 0);
	// Rows of four, or of three where those come out fuller.
	const columns = $derived.by(() => {
		const count = tiles.length + (rate === undefined ? 0 : 1);
		if (count < 3) return count === 1 ? 'sm:grid-cols-1' : 'sm:grid-cols-2';
		return [3, 5, 6, 9].includes(count) ? 'sm:grid-cols-3' : 'sm:grid-cols-4';
	});

	function shortDay(day: string) {
		return new Date(day).toLocaleDateString(getLocaleTag(), {
			month: 'short',
			day: 'numeric',
			timeZone: 'UTC'
		});
	}
</script>

{#snippet tile(label: string, Icon: typeof numberLabels.seen.icon | undefined, name?: NumberKey)}
	<div class="-me-px -mb-px flex flex-col justify-between gap-1 border-e border-b p-3">
		<dt class="text-xs [overflow-wrap:anywhere] text-muted-foreground">{label}</dt>
		<dd class="flex items-center gap-2 text-lg font-semibold tabular-nums">
			{#if Icon}<Icon class="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />{/if}
			{#if name}
				<NumberValue numbers={totals} {name} {commentsHref} {onleave} />
			{:else if rate !== undefined}
				{formatShare(rate)}
			{/if}
		</dd>
	</div>
{/snippet}

<!-- Of a post on several channels, each channel says itself that it gives no numbers.
     Previously measured totals still belong to the post. -->
{#if missing || any || !analytics.none}
	<section
		aria-labelledby="{uid}-numbers"
		aria-busy={analytics.refreshing}
		data-testid="post-numbers"
	>
		<div class="mb-2 flex min-h-8 items-center gap-1">
			<svelte:element this={`h${headingLevel}`} id="{uid}-numbers" class="text-sm font-semibold"
				>{m.common_analytics()}</svelte:element
			>
			{#if analytics.updatedAt}
				<Tip label={formatFullTimestamp(analytics.updatedAt)}>
					{#snippet trigger(props)}
						<time
							{...props}
							tabindex="-1"
							class="ms-auto text-xs text-muted-foreground"
							datetime={analytics.updatedAt}
							>{m.links_updated({ time: formatActivityTime(analytics.updatedAt) })}</time
						>
					{/snippet}
				</Tip>
			{/if}
			{#if canRefresh && !analytics.none}
				<Button
					variant="ghost"
					size="icon"
					class={['-me-1.5 text-muted-foreground', !analytics.updatedAt && 'ms-auto']}
					aria-label={m.common_refresh()}
					aria-disabled={analytics.refreshing}
					onclick={() => void analytics.refresh()}
				>
					<ThemeIcon
						role="refresh"
						class={[
							'size-4',
							analytics.refreshing &&
								'animate-spin motion-reduce:animate-none motion-reduce:opacity-40'
						]}
					/>
				</Button>
			{/if}
		</div>
		{#if any}
			<div class="overflow-hidden rounded-xl border bg-card">
				{#if charted}
					<div class="border-b p-3" data-testid="post-numbers-growth">
						<p class="text-xs text-muted-foreground">{numberLabel(totals, 'seen')}</p>
						<p class="mt-0.5 mb-3 text-2xl font-semibold tabular-nums">
							<NumberValue numbers={totals} name="seen" />
						</p>
						{#if growth.length > 2}
							<AreaChart
								data={growth}
								x={(point) => shortDay(point.date)}
								at={(point) => Date.parse(point.date)}
								series={[
									{ label: numberLabel(totals, 'seen'), value: 'value', color: 'var(--primary)' }
								]}
								height={chartHeight}
								locale={getLocaleTag()}
								ariaLabel={numberLabel(totals, 'seen')}
							/>
						{:else}
							<Skeleton style="height: {chartHeight}px" />
						{/if}
					</div>
				{/if}
				{#if tiles.length > 0}
					<dl class={['grid grid-cols-2', columns]}>
						{#each tiles as key (key)}
							{@render tile(numberLabel(totals, key), numberLabels[key].icon, key)}
						{/each}
						{#if rate !== undefined}{@render tile(m.analytics_engagement_rate(), undefined)}{/if}
					</dl>
				{/if}
			</div>
			{#if missing}
				<p class="mt-2 text-xs text-muted-foreground"><NumbersNote {missing} {accountId} /></p>
			{/if}
		{:else if analytics.failed}
			<InlineNotice tone="error" message={m.analytics_failed_load()}>
				{#snippet actions()}
					<Button variant="outline" onclick={analytics.retry}>{m.common_retry()}</Button>
				{/snippet}
			</InlineNotice>
		{:else if analytics.loading}
			<Skeleton class={['rounded-xl', analytics.growthLoading ? 'h-90' : 'h-[4.5rem]']} />
		{:else}
			<p class="text-muted-foreground">
				{#if missing}<NumbersNote {missing} {accountId} />{:else}{m.postmovo_post_no_numbers()}{/if}
			</p>
		{/if}
	</section>
{/if}
