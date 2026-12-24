<script lang="ts">
	// How much went out and what it got, each by network and over time.
	import { BarChart } from '@openpost/ui/components/charts';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { getPlatformName } from '#lib/utils.ts';
	import ChartCard from '../kit/chart-card.svelte';
	import PickMenu from '../kit/pick-menu.svelte';
	import PlatformTile from '../platform-tile.svelte';
	import {
		byPlatform,
		metricOf,
		overTime,
		reportedMetrics,
		stepLength,
		together,
		type MetricKey,
		type PostDay
	} from './breakdown.ts';
	import { compact, metricIcon, metricLabel, stepName, stepWord } from './metrics.ts';

	let {
		days,
		range,
		rangeName
	}: {
		days: readonly PostDay[];
		range: { start: string; end: string };
		/** "Last 30 days", after the length of a step. */
		rangeName: string;
	} = $props();

	const platformsAtMost = 10;
	const locale = getLocaleTag();
	const height = 260;
	const color = 'var(--chart-1)';

	const length = $derived(stepLength(range));
	const steps = $derived(overTime(days, range));
	const platforms = $derived(byPlatform(days));
	const published = $derived(days.reduce((sum, day) => sum + day.published, 0));
	const perStep = $derived(`${stepWord(length)} · ${rangeName}`);

	const metrics = $derived(reportedMetrics(days));
	let picked = $state<MetricKey>('likes');
	const metric = $derived(metrics.includes(picked) ? picked : (metrics[0] ?? picked));
	const byMetric = $derived(
		platforms
			.flatMap(({ platform, total }) => {
				const value = metricOf(total, metric);
				return value === undefined ? [] : [{ platform, value }];
			})
			.sort((a, b) => b.value - a.value)
			.slice(0, platformsAtMost)
	);
	const metricTotal = $derived(metricOf(together(days), metric) ?? 0);

	const name = (row: { platform: string }) => getPlatformName(row.platform);
	const topBy = (count: number, what: string) =>
		count === 0
			? ''
			: m.postmovo_analytics_top_by({
					count: Math.min(count, platformsAtMost),
					metric: what.toLocaleLowerCase(locale)
				});
</script>

{#snippet mark(row: { platform: string })}
	<PlatformTile platform={row.platform} glyph={11} class="size-4 rounded-[3px]" />
{/snippet}
{#snippet choice()}
	{#if metrics.length > 1}
		<PickMenu
			label={m.postmovo_analytics_metric_per_platform({ metric: '' }).trim()}
			value={metric}
			options={metrics.map((key) => ({ value: key, label: metricLabel(key) }))}
			onpick={(key) => (picked = key)}
			testId="insights-metric"
		/>
	{/if}
{/snippet}

<ChartCard
	title={m.postmovo_analytics_posts_per_platform()}
	description={topBy(platforms.length, m.common_posts())}
	total={compact(published)}
	totalLabel={m.postmovo_analytics_in_total()}
	empty={published === 0}
	testId="insights-posts-platform"
>
	<BarChart
		data={platforms.slice(0, platformsAtMost)}
		x={name}
		xMark={mark}
		series={[{ label: m.common_posts(), value: (row) => row.total.published, color }]}
		labels="all"
		format={compact}
		{height}
		{locale}
		ariaLabel={m.postmovo_analytics_posts_per_platform()}
	/>
</ChartCard>
<ChartCard
	title={m.postmovo_analytics_posts_over_time()}
	description={perStep}
	total={compact(published)}
	totalLabel={m.postmovo_analytics_in_total()}
	empty={published === 0}
	testId="insights-posts-time"
>
	<BarChart
		data={steps}
		x={(step) => stepName(step.start, length)}
		series={[{ label: m.common_posts(), value: (step) => step.total.published, color }]}
		labels="all"
		format={compact}
		{height}
		{locale}
		ariaLabel={m.postmovo_analytics_posts_over_time()}
	/>
</ChartCard>
<ChartCard
	title={m.postmovo_analytics_metric_per_platform({ metric: metricLabel(metric) })}
	icon={metricIcon(metric)}
	description={topBy(byMetric.length, metricLabel(metric))}
	total={compact(metricTotal)}
	totalLabel={m.postmovo_analytics_in_total()}
	tools={choice}
	empty={byMetric.length === 0}
	testId="insights-metric-platform"
>
	<BarChart
		data={byMetric}
		x={name}
		xMark={mark}
		series={[{ label: metricLabel(metric), value: 'value', color }]}
		labels="all"
		format={compact}
		{height}
		{locale}
		ariaLabel={m.postmovo_analytics_metric_per_platform({ metric: metricLabel(metric) })}
	/>
</ChartCard>
<ChartCard
	title={m.postmovo_analytics_metric_over_time({ metric: metricLabel(metric) })}
	icon={metricIcon(metric)}
	description={perStep}
	total={compact(metricTotal)}
	totalLabel={m.postmovo_analytics_in_total()}
	empty={byMetric.length === 0}
	testId="insights-metric-time"
>
	<BarChart
		data={steps}
		x={(step) => stepName(step.start, length)}
		series={[
			{
				label: metricLabel(metric),
				value: (step) => metricOf(step.total, metric) ?? 0,
				color
			}
		]}
		labels="all"
		format={compact}
		{height}
		{locale}
		ariaLabel={m.postmovo_analytics_metric_over_time({ metric: metricLabel(metric) })}
	/>
</ChartCard>
