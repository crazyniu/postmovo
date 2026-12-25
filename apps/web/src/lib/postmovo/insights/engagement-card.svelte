<script lang="ts">
	// What the posts got over time. Reactions and views have a chart each, one
	// under the other: thousands of views would press the likes flat.
	import { AreaChart, type ChartSeries } from '@openpost/ui/components/charts';
	import { Checkbox } from '@openpost/ui/components/checkbox';
	import { Percent, Clock } from '@lucide/svelte';
	import { commaList, getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import ChartCard from '../kit/chart-card.svelte';
	import { formatWatchTime } from '../watch-time.ts';
	import {
		audienceKeys,
		metricOf,
		overTime,
		rateOf,
		reactionKeys,
		reportedMetrics,
		stepLength,
		together,
		type MetricKey,
		type PostDay,
		type Step
	} from './breakdown.ts';
	import {
		compact,
		metricColor,
		metricIcon,
		metricLabel,
		rateText,
		stepName,
		stepWord
	} from './metrics.ts';

	let {
		days,
		range,
		rangeName,
		watchTime
	}: {
		days: readonly PostDay[];
		range: { start: string; end: string };
		rangeName: string;
		/** Milliseconds watched, where a network reports it. */
		watchTime?: number;
	} = $props();

	const locale = getLocaleTag();
	const uid = $props.id();
	const length = $derived(stepLength(range));
	const steps = $derived(overTime(days, range));
	const total = $derived(together(days));
	const reported = $derived(reportedMetrics(days));
	const rate = $derived(rateOf(total));

	let hidden = $state<MetricKey[]>(['shares', 'saves', 'clicks', 'impressions', 'reach']);
	// The first number of a chart is drawn when none of the usual ones is reported.
	const drawn = (keys: readonly MetricKey[]) => {
		const here = keys.filter((key) => reported.includes(key));
		return here.filter((key) => !hidden.includes(key));
	};
	function show(key: MetricKey, on: boolean) {
		hidden = on ? hidden.filter((other) => other !== key) : [...hidden, key];
	}
	const charts = $derived(
		[drawn(reactionKeys), drawn(audienceKeys)].flatMap((keys) => {
			const [first, ...rest] = keys.map(
				(key): ChartSeries<Step> => ({
					label: metricLabel(key),
					value: (step) => metricOf(step.total, key) ?? 0,
					color: metricColor(key)
				})
			);
			return first ? [{ id: keys.join(), series: [first, ...rest] as const }] : [];
		})
	);
	const height = $derived(charts.length > 1 ? 160 : 300);
</script>

<ChartCard
	title={m.postmovo_analytics_engagement_over_time()}
	description="{stepWord(length)} · {rangeName}"
	empty={reported.length === 0}
	wide
	testId="insights-engagement"
>
	<div class="grid grid-cols-[minmax(0,5fr)_minmax(0,3fr)] gap-8">
		<div class="grid min-h-75 content-center gap-3">
			{#each charts as chart (chart.id)}
				<AreaChart
					data={steps}
					x={(step) => stepName(step.start, length)}
					series={chart.series}
					fill={chart.series.length === 1}
					legend={false}
					format={compact}
					{height}
					{locale}
					ariaLabel={commaList(chart.series.map((entry) => entry.label))}
				/>
			{/each}
		</div>
		<div data-slot="metric-list">
			{#each reported as key (key)}
				{@const Icon = metricIcon(key)}
				<div data-slot="metric">
					<Checkbox
						id="{uid}-{key}"
						checked={!hidden.includes(key)}
						onCheckedChange={(on) => show(key, on === true)}
					/>
					<label for="{uid}-{key}" class="flex items-center gap-2">
						{metricLabel(key)}
						{#if !hidden.includes(key)}
							<i data-slot="metric-mark" style:background={metricColor(key)}></i>
						{/if}
					</label>
					<Icon class="size-4 text-muted-foreground" aria-hidden="true" />
					<span class="text-base font-semibold tabular-nums"
						>{compact(metricOf(total, key) ?? 0)}</span
					>
				</div>
			{/each}
			{#if rate !== null}
				{@render fixed(Percent, m.analytics_engagement_rate(), rateText(rate))}
			{/if}
			{#if watchTime !== undefined}
				{@render fixed(Clock, m.analytics_watch_time(), formatWatchTime(watchTime))}
			{/if}
		</div>
	</div>
</ChartCard>

{#snippet fixed(Icon: typeof Percent, label: string, value: string)}
	<div data-slot="metric">
		<span class="col-start-2">{label}</span>
		<Icon class="size-4 text-muted-foreground" aria-hidden="true" />
		<span class="text-base font-semibold tabular-nums">{value}</span>
	</div>
{/snippet}
