<script lang="ts">
	// How each network did. A row narrows the page to it.
	import { m } from '#lib/paraglide/messages.js';
	import { getPlatformName } from '#lib/utils.ts';
	import DataTable from '../kit/data-table.svelte';
	import type { TableColumn } from '../kit/table.ts';
	import PlatformTile from '../platform-tile.svelte';
	import {
		byPlatform,
		metricOf,
		rateOf,
		type MetricKey,
		type PlatformTotal,
		type PostDay
	} from './breakdown.ts';
	import { compact, metricLabel, rateText } from './metrics.ts';

	let {
		days,
		onpick
	}: {
		days: readonly PostDay[];
		/** Shows only this network. */
		onpick: (platform: string) => void;
	} = $props();

	const number = (key: MetricKey): TableColumn<PlatformTotal> => ({
		id: key,
		label: metricLabel(key),
		text: ({ total }) => {
			const value = metricOf(total, key);
			return value === undefined ? '–' : compact(value);
		},
		end: true,
		width: '13%'
	});
	const columns: TableColumn<PlatformTotal>[] = [
		{
			id: 'platform',
			label: m.calendar_platform_filter(),
			cell: platform,
			fill: true,
			min: '12rem'
		},
		{
			id: 'posts',
			label: m.common_posts(),
			text: ({ total }) => compact(total.published),
			end: true,
			width: '13%'
		},
		{
			id: 'engagement',
			label: m.analytics_summary_engagement(),
			text: ({ total }) => (total.engagement.measured ? compact(total.engagement.value) : '–'),
			end: true,
			width: '13%'
		},
		number('views'),
		number('impressions'),
		number('reach'),
		{
			id: 'rate',
			label: m.analytics_engagement_rate(),
			cell: rate,
			end: true,
			width: '13%'
		}
	];
</script>

{#snippet platform(row: PlatformTotal)}
	<button
		type="button"
		class="flex items-center gap-2 rounded-sm font-medium focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
		onclick={() => onpick(row.platform)}
	>
		<PlatformTile platform={row.platform} glyph={12} class="size-4.5 rounded-sm" />
		{getPlatformName(row.platform)}
	</button>
{/snippet}

{#snippet rate({ total }: PlatformTotal)}
	<span data-slot="name-tag">{rateText(rateOf(total)) || '–'}</span>
{/snippet}

<DataTable
	label={m.postmovo_analytics_posts_per_platform()}
	rows={byPlatform(days)}
	{columns}
	rowId={(row) => row.platform}
	rowName={(row) => getPlatformName(row.platform)}
	onopen={(row) => onpick(row.platform)}
	density="compact"
	testId="insights-platforms"
/>
