<script lang="ts">
	import { BarChart } from '@openpost/ui/components/charts';
	import { Button } from '@openpost/ui/components/button';
	import { Panel } from '@openpost/ui/components/panel';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import type { TrackedLinkReport } from '#lib/query/tracked-links.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import ChartCard from '#lib/postmovo/kit/chart-card.svelte';
	import { formatClicks } from './format.ts';
	import {
		breakdownLabel,
		breakdownRows,
		dimensionLabel,
		type BreakdownDimension
	} from './report-labels.ts';

	let {
		dimension,
		report,
		onlink
	}: {
		dimension: BreakdownDimension;
		report: TrackedLinkReport;
		onlink?: (id: string) => void;
	} = $props();
	const limit = 5;
	let expanded = $state(false);
	const rows = $derived(breakdownRows(report, dimension));
	const percent = $derived(
		new Intl.NumberFormat(getLocaleTag(), { style: 'percent', maximumFractionDigits: 1 })
	);
	const title = $derived(dimensionLabel(dimension));

	// Missing hours in a sparse rollup have no clicks. Keep midnight through 23:00 in order.
	const hourly = $derived.by(() => {
		const counts = new Map(rows.map((row) => [Number(row.label), row.clicks]));
		return Array.from({ length: 24 }, (_, hour) => ({
			label: breakdownLabel('hour', String(hour), report.links),
			clicks: counts.get(hour) ?? 0
		}));
	});

	function flag(code: string) {
		return /^[A-Z]{2}$/.test(code)
			? String.fromCodePoint(...[...code].map((letter) => letter.charCodeAt(0) + 127397))
			: '';
	}
</script>

{#if dimension === 'hour'}
	<ChartCard
		{title}
		description={workspaceCtx.settingsReady ? workspaceCtx.settings.timezone || 'UTC' : ''}
		wide
	>
		<BarChart
			data={hourly}
			x="label"
			series={[{ label: m.common_clicks(), value: 'clicks', color: 'var(--chart-1)' }]}
			height={154}
			format={formatClicks}
			locale={getLocaleTag()}
			ariaLabel={title}
		/>
	</ChartCard>
{:else}
	<Panel {title} tools={unit}>
		<ol class="space-y-1">
			{#each expanded ? rows : rows.slice(0, limit) as row (row.label)}
				{@const label = breakdownLabel(dimension, row.label, report.links)}
				{@const link = dimension === 'link' && report.links.find((item) => item.id === row.label)}
				{@const share = report.clicks > 0 ? row.clicks / report.clicks : 0}
				<li class="relative flex min-h-9 items-center gap-2 px-2">
					<span
						class="absolute inset-y-0 start-0 bg-primary/10"
						style:width={Math.min(100, share * 100) + '%'}
						aria-hidden="true"
					></span>
					{#if dimension === 'country' && flag(row.label)}
						<span class="relative" aria-hidden="true">{flag(row.label)}</span>
					{/if}
					{#if link && onlink}
						<button
							type="button"
							class="relative min-w-0 flex-1 truncate rounded-sm text-start font-medium underline-offset-4 hover:underline focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
							title={label}
							onclick={() => onlink(link.id)}><bdi>{link.title || label}</bdi></button
						>
					{:else}
						<span class="relative min-w-0 flex-1 truncate" title={label}><bdi>{label}</bdi></span>
					{/if}
					<span class="relative font-semibold tabular-nums">{formatClicks(row.clicks)}</span>
					<span class="relative min-w-[6ch] text-end text-xs text-muted-foreground tabular-nums"
						>{percent.format(share)}</span
					>
				</li>
			{/each}
		</ol>
		{#if rows.length > limit}
			<Button
				variant="ghost"
				size="sm"
				class="mt-1"
				aria-expanded={expanded}
				onclick={() => (expanded = !expanded)}
			>
				{expanded ? m.links_show_less() : m.common_show_more()}
				<span class="sr-only">{title}</span>
			</Button>
		{/if}
	</Panel>
{/if}

{#snippet unit()}<span>{m.common_clicks()}</span>{/snippet}
