<script lang="ts">
	// When posts did best, and how the accounts' followers moved.
	import { AreaChart, type ChartSeries } from '@openpost/ui/components/charts';
	import type { components } from '#lib/api/types.js';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { getPlatformName } from '#lib/utils.ts';
	import ChartCard from '../kit/chart-card.svelte';
	import HeatLegend from '../kit/heat-legend.svelte';
	import HeatMap from '../kit/heat-map.svelte';
	import { bestHours, hourScores, type HourScore, type PostHour } from './breakdown.ts';
	import { followerLines, type FollowerDay } from './followers.ts';
	import { compact, hourName, shortDay, weekdayName } from './metrics.ts';

	type Account = components['schemas']['AccountOverview'];
	let {
		hours,
		weekStartsOn,
		accounts,
		shown,
		accountName
	}: {
		hours: readonly PostHour[];
		weekStartsOn: number;
		/** Every account of the workspace: each keeps its colour whatever is filtered. */
		accounts: readonly Account[];
		/** The ids the filters leave; none means every one. */
		shown: readonly string[];
		accountName: (account: Account) => string;
	} = $props();

	const locale = getLocaleTag();
	const scores = $derived(hourScores(hours));
	const best = $derived(bestHours(scores));
	const weekdays = $derived(Array.from({ length: 7 }, (_, index) => (weekStartsOn + index) % 7));
	const hourNames = Array.from({ length: 24 }, (_, hour) => hourName(hour));
	const score = new Intl.NumberFormat(locale, { maximumFractionDigits: 1 });
	const moment = (hour: HourScore) => `${weekdayName(hour.weekday)} ${hourNames[hour.hour] ?? ''}`;

	const followers = $derived(followerLines(accounts, shown));
	// One name can stand for accounts on several networks.
	function lineName(account: Account): string {
		const name = accountName(account);
		const shared = followers.lines.filter((line) => accountName(line.account) === name).length > 1;
		return shared ? `${name} (${getPlatformName(account.platform)})` : name;
	}
	const lines = $derived(
		followers.lines.map(
			({ account, color }): ChartSeries<FollowerDay> => ({
				label: lineName(account),
				value: (day) => day.values.get(account.id) ?? Number.NaN,
				color
			})
		)
	);
	const [first, ...rest] = $derived(lines);
</script>

{#snippet legend()}<HeatLegend />{/snippet}

<ChartCard
	title={m.postmovo_analytics_best_time()}
	tools={best.length ? legend : undefined}
	empty={best.length === 0}
	testId="insights-best-time"
>
	<HeatMap
		label={m.postmovo_analytics_best_time()}
		rows={weekdays.map(weekdayName)}
		columns={hourNames}
		cellAt={(row, hour) => {
			const found = scores.find((cell) => cell.weekday === weekdays[row] && cell.hour === hour);
			return found && { ...found, value: found.score };
		}}
		cellLabel={(cell) =>
			m.postmovo_analytics_hour_score({
				time: moment(cell),
				score: score.format(cell.score),
				count: m.calendar_day_posts_summary({ count: cell.published })
			})}
	/>
	<p class="flex flex-wrap items-center gap-1.5">
		<span class="text-muted-foreground">{m.postmovo_analytics_best_times()}</span>
		{#each best as hour (`${hour.weekday}-${hour.hour}`)}
			<span data-slot="name-tag"
				><span class="text-foreground">{moment(hour)}</span> · {score.format(hour.score)}</span
			>
		{/each}
	</p>
</ChartCard>
<ChartCard
	title={m.postmovo_analytics_followers_over_time()}
	description={first ? m.postmovo_analytics_top_accounts({ count: followers.lines.length }) : ''}
	total={compact(followers.total)}
	totalLabel={m.postmovo_analytics_in_total()}
	empty={!first || followers.days.length < 2}
	testId="insights-followers"
>
	{#if first}
		<AreaChart
			data={followers.days}
			x={(day) => shortDay(day.date)}
			series={[first, ...rest]}
			fill={lines.length === 1}
			legend
			format={compact}
			height={lines.length > 1 ? 210 : 250}
			{locale}
			ariaLabel={m.postmovo_analytics_followers_over_time()}
		/>
	{/if}
</ChartCard>
