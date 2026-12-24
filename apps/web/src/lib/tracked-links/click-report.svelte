<!-- Trend and breakdowns for one link, one post or the whole Workspace. -->
<script lang="ts">
	import { downloadBlob } from '#lib/download-blob.ts';
	import { AreaChart, BarChart } from '@openpost/ui/components/charts';
	import { Button } from '@openpost/ui/components/button';
	import { Skeleton } from '@openpost/ui/components/skeleton';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { toUserMessage } from '#lib/errors.ts';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import ChartCard from '#lib/postmovo/kit/chart-card.svelte';
	import ListHeading from '#lib/postmovo/kit/list-heading.svelte';
	import PickMenu from '#lib/postmovo/kit/pick-menu.svelte';
	import StatStrip from '#lib/postmovo/kit/stat-strip.svelte';
	import type { Stat } from '#lib/postmovo/kit/stats.ts';
	import Breakdown from './breakdown.svelte';
	import type { TrackedLinkReport } from '#lib/query/tracked-links.ts';
	import { writeCSV } from './csv.ts';
	import { formatClicks, formatDay, formatMoment } from './format.ts';
	import { BREAKDOWN_DIMENSIONS } from './report-labels.ts';

	interface Props {
		report?: TrackedLinkReport;
		days: number;
		ondays: (days: number) => void;
		error?: unknown;
		onretry: () => void;
		/** Names the downloaded file. */
		filename: string;
		/** Opens a link of the breakdown. */
		onlink?: (id: string) => void;
		/** False when no measured link belongs to this view alone, so a total would mislead. */
		attributable?: boolean;
	}

	let {
		report,
		days,
		ondays,
		error,
		onretry,
		filename,
		onlink,
		attributable = true
	}: Props = $props();

	const uid = $props.id();
	const dimensions = $derived(
		BREAKDOWN_DIMENSIONS.filter((dimension) => {
			const rows = report?.breakdowns.filter((item) => item.dimension === dimension).length ?? 0;
			// Which links were opened matters where there is a list of them to go to.
			if (dimension === 'link') return Boolean(onlink) && rows > 0;
			// One destination says nothing; it only counts once a link had several.
			return dimension === 'target' ? rows > 1 : rows > 0;
		})
	);
	const best = $derived(
		report?.daily.reduce<(typeof report.daily)[number] | undefined>(
			(top, day) => (!top || day.clicks > top.clicks ? day : top),
			undefined
		)
	);
	const average = $derived(new Intl.NumberFormat(getLocaleTag(), { maximumFractionDigits: 1 }));
	const updated = $derived(report ? formatMoment(report.updated_at) : '');
	// A partial zero means "not counted yet", never "nobody clicked".
	const total = $derived(
		!report || report.days !== days || !attributable || (report.partial && report.clicks === 0)
			? ''
			: formatClicks(report.clicks)
	);
	const stats = $derived.by((): Stat[] => {
		const clicks: Stat = { id: 'clicks', label: m.common_clicks(), value: total };
		if (!report || !attributable || !best?.clicks || report.partial) return [clicks];
		const perDay = report.clicks / report.days;
		return [
			clicks,
			{
				id: 'average',
				label: m.links_daily_average(),
				value: perDay < 0.1 ? '<' + average.format(0.1) : average.format(perDay)
			},
			{
				id: 'best',
				label: m.links_best_day(),
				value: formatDay(best.day),
				note:
					best.clicks === 1
						? m.links_one_click()
						: m.links_click_total({ count: formatClicks(best.clicks) })
			}
		];
	});
	type Day = TrackedLinkReport['daily'][number];
	const chart = {
		x: (item: Day) => formatDay(item.day),
		series: [
			{ label: m.common_clicks(), value: (item: Day) => item.clicks, color: 'var(--chart-1)' }
		] as const,
		height: 192,
		format: formatClicks,
		locale: getLocaleTag(),
		ariaLabel: m.links_tracked_clicks()
	};
	const ranges = $derived([
		...[7, 30, 90].map((value) => ({
			value: String(value),
			label: m.analytics_range_days({ days: value })
		})),
		{ value: '365', label: m.analytics_range_year() }
	]);

	function exportReport() {
		if (!report) return;
		const urls = new Map(report.links.map((link) => [link.id, link.short_url]));
		const csv = writeCSV([
			['dimension', 'label', 'clicks'],
			...report.daily.map((item) => ['day', item.day, item.clicks]),
			...report.breakdowns.map((item) => [
				item.dimension,
				item.dimension === 'link' ? (urls.get(item.label) ?? item.label) : item.label,
				item.clicks
			])
		]);
		downloadBlob(new Blob([csv], { type: 'text/csv;charset=utf-8' }), `${filename}-clicks.csv`);
	}
</script>

<section
	data-slot="page-stack"
	aria-busy={report && report.days !== days}
	aria-labelledby={`${uid}-clicks`}
	data-testid="click-report"
>
	<ListHeading id={`${uid}-clicks`} title={m.links_tracked_clicks()}>
		<div class="flex gap-2">
			<PickMenu
				label={m.analytics_range_label()}
				value={String(days)}
				options={ranges}
				onpick={(value) => ondays(Number(value))}
				testId="clicks-period"
			/>
			<Button
				variant="outline"
				size="icon"
				aria-label={m.settings_audit_export_csv()}
				title={m.settings_audit_export_csv()}
				disabled={!report?.daily.length || report.days !== days}
				onclick={exportReport}
			>
				<ThemeIcon role="download" class="size-4" />
			</Button>
		</div>
	</ListHeading>

	{#if error}
		<InlineNotice tone="error" message={toUserMessage(error, m.links_report_failed())}>
			{#snippet actions()}
				<Button variant="outline" onclick={onretry}>{m.common_retry()}</Button>
			{/snippet}
		</InlineNotice>
	{/if}

	{#if !report || report.days !== days}
		{#if !error}<Skeleton class="h-64 w-full" />{/if}
	{:else}
		<div aria-live="polite"><StatStrip {stats} testId="clicks-numbers" /></div>
		{@const clicked = report.daily.some((item) => item.clicks > 0)}
		{#if clicked || attributable}
			<ChartCard
				title={m.common_clicks()}
				description={m.postmovo_analytics_per_day()}
				empty={!clicked}
				emptyText={report.partial ? m.links_counting() : m.links_no_clicks()}
			>
				{#if days > 30}
					<AreaChart data={report.daily} {...chart} />
				{:else}
					<BarChart data={report.daily} {...chart} labels="all" />
				{/if}
			</ChartCard>
		{/if}

		{#if dimensions.length}
			<div data-slot="chart-grid" role="group" aria-label={m.links_breakdown()}>
				{#each dimensions as dimension (dimension)}
					<Breakdown {dimension} {report} {onlink} />
				{/each}
			</div>
		{/if}
		{#if days > 30 && report.clicks > 0}
			<div class="flex flex-wrap items-center gap-2 text-muted-foreground">
				{m.links_breakdown_window()}
				<Button variant="outline" onclick={() => ondays(30)}
					>{m.analytics_range_days({ days: 30 })}</Button
				>
			</div>
		{/if}

		<p class="text-xs text-muted-foreground">
			{[
				updated ? m.links_updated({ time: updated }) : '',
				report.partial ? m.links_partial() : '',
				m.links_method()
			]
				.filter(Boolean)
				.join(' · ')}
		</p>
	{/if}
</section>
