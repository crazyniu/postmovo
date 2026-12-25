<script lang="ts">
	// What worked: the formats, how often to post, and how fast engagement comes.
	import { AreaChart, DotChart, type ChartSeries } from '@openpost/ui/components/charts';
	import { Badge } from '@openpost/ui/components/badge';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import type { ThemeIconRole } from '@openpost/ui/themes/index';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { getPlatformName } from '#lib/utils.ts';
	import ChartCard from '../kit/chart-card.svelte';
	import IconTile from '../kit/icon-tile.svelte';
	import Meter from '../kit/meter.svelte';
	import PlatformTile from '../platform-tile.svelte';
	import {
		formatScores,
		hoursUntil,
		paces,
		rateByPace,
		type EngagementPace,
		type PaceID,
		type PostDay,
		type PostFormat
	} from './breakdown.ts';
	import { changeText, formatName, longHours, rateText, shortHours } from './metrics.ts';
	import { networkSlot, seriesColors } from './series-colors.ts';

	let {
		part,
		days,
		range,
		formats,
		pace,
		pacePosts
	}: {
		/** The formats stand above the page's tables, the other two below them. */
		part: 'formats' | 'habits';
		days: readonly PostDay[];
		range: { start: string; end: string };
		formats: readonly PostFormat[];
		pace: readonly EngagementPace[];
		pacePosts: number;
	} = $props();

	const locale = getLocaleTag();
	const count = (posts: number) => m.calendar_day_posts_summary({ count: posts });

	const scores = $derived(formatScores(formats));
	const highest = $derived(Math.max(0, ...scores.formats.map((format) => format.rate ?? 0)));
	const formatIcon = (profile: string): ThemeIconRole =>
		profile.includes('video')
			? 'video'
			: profile === 'image_post' || profile === 'carousel' || profile === 'story'
				? 'image'
				: profile === 'link_share'
					? 'link'
					: 'file';

	const cadences = $derived(rateByPace(days, range));
	type PaceStep = (typeof paces)[number];
	const colors = $derived(
		seriesColors(
			cadences.map(({ platform }) => platform),
			networkSlot
		)
	);
	const lines = $derived(
		cadences.map(
			({ platform, rates }): ChartSeries<PaceStep> => ({
				label: getPlatformName(platform),
				value: (step) => rates.get(step.id) ?? Number.NaN,
				color: colors.get(platform) ?? 'var(--chart-1)'
			})
		)
	);
	const [first, ...rest] = $derived(lines);
	const paceWord = (id: PaceID) =>
		m.postmovo_analytics_a_week({ count: paces.find((step) => step.id === id)?.label ?? '' });

	const growth = $derived([{ hours: 0, share: 0 }, ...pace]);
	const half = $derived(hoursUntil(pace, 0.5));
	const most = $derived(hoursUntil(pace, 0.8));
	const quarters = { min: 0, max: 100, ticks: [0, 25, 50, 75, 100] };
</script>

{#if part === 'formats'}
	<ChartCard
		title={m.postmovo_analytics_formats()}
		total={scores.average === null
			? ''
			: m.postmovo_analytics_average({ rate: rateText(scores.average) })}
		empty={scores.formats.length === 0}
		testId="insights-formats"
	>
		<ul class="grid gap-2">
			{#each scores.formats as format (format.profile)}
				<li data-slot="result-row" data-best={format.best || undefined}>
					<IconTile icon={formatIcon(format.profile)} />
					<div class="min-w-0 flex-1">
						<p class="flex items-center gap-2 font-medium">
							{formatName(format.profile)}
							{#if format.best}<Badge variant="info">{m.postmovo_analytics_best()}</Badge>{/if}
						</p>
						<p class="text-muted-foreground">
							{count(format.published)}
							{#if format.against !== null && !format.best && scores.formats.length > 1}
								({m.postmovo_analytics_against_average({ change: changeText(format.against) })})
							{/if}
						</p>
					</div>
					<div class="w-1/5">
						<Meter
							label={formatName(format.profile)}
							used={format.rate ?? 0}
							limit={highest}
							plain
						/>
					</div>
					<span class="w-14 text-end font-medium tabular-nums">{rateText(format.rate) || '–'}</span>
				</li>
			{/each}
		</ul>
	</ChartCard>
{:else}
	<ChartCard
		title={m.postmovo_analytics_frequency()}
		description={m.postmovo_analytics_frequency_hint()}
		empty={!first}
		testId="insights-frequency"
	>
		{#if first}
			<DotChart
				data={paces}
				x={(step) => step.label}
				series={[first, ...rest]}
				format={(value) => rateText(value)}
				height={220}
				{locale}
				ariaLabel={m.postmovo_analytics_frequency()}
			/>
			<div class="grid gap-2">
				<p class="text-muted-foreground">{m.postmovo_analytics_best_frequency()}</p>
				<p class="flex flex-wrap gap-1.5">
					{#each cadences as { platform, best } (platform)}
						<span data-slot="name-tag">
							<PlatformTile {platform} glyph={10} class="size-3.5 rounded-[3px]" />
							<span class="text-foreground">{getPlatformName(platform)}</span>
							{paceWord(best.pace)} · {rateText(best.rate)}
						</span>
					{/each}
				</p>
			</div>
		{/if}
	</ChartCard>
	<ChartCard
		title={m.postmovo_analytics_buildup()}
		description={pace.length ? m.postmovo_analytics_buildup_hint({ count: count(pacePosts) }) : ''}
		empty={pace.length === 0}
		emptyText={m.postmovo_analytics_buildup_empty()}
		testId="insights-buildup"
	>
		<AreaChart
			data={growth}
			x={(step) => shortHours(step.hours)}
			series={[
				{
					label: m.analytics_summary_engagement(),
					value: (step) => step.share * 100,
					color: 'var(--chart-1)'
				}
			]}
			scale={quarters}
			dots
			format={(value) => rateText(value)}
			height={250}
			{locale}
			ariaLabel={m.postmovo_analytics_buildup()}
		/>
		{#if half}
			<p class="flex items-center gap-1.5">
				<ThemeIcon role="sparkles" class="size-3.5 text-primary" />
				{m.postmovo_analytics_buildup_half({ time: longHours(half) })}
				{#if most}· {m.postmovo_analytics_buildup_most({ time: longHours(most) })}{/if}
			</p>
		{/if}
	</ChartCard>
{/if}
