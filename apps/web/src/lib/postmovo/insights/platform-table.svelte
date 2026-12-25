<script lang="ts">
	// How each network did. A row narrows the page to it.
	import CellButton from '#lib/postmovo/kit/cell-button.svelte';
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
		by: ({ total }) => metricOf(total, key),
		end: true,
		width: '13%'
	});
	const columns: TableColumn<PlatformTotal>[] = [
		{
			id: 'platform',
			label: m.calendar_platform_filter(),
			cell: platform,
			fill: true,
			by: ({ platform }) => getPlatformName(platform),
			min: '12rem'
		},
		{
			id: 'posts',
			label: m.common_posts(),
			text: ({ total }) => compact(total.published),
			by: ({ total }) => total.published,
			end: true,
			width: '13%'
		},
		{
			id: 'engagement',
			label: m.analytics_summary_engagement(),
			text: ({ total }) => (total.engagement.measured ? compact(total.engagement.value) : '–'),
			by: ({ total }) => (total.engagement.measured ? total.engagement.value : undefined),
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
			by: ({ total }) => rateOf(total),
			end: true,
			width: '13%'
		}
	];
</script>

{#snippet platform(row: PlatformTotal)}
	<CellButton class="flex items-center gap-2" onclick={() => onpick(row.platform)}>
		<PlatformTile platform={row.platform} glyph={12} class="size-4.5 rounded-sm" />
		{getPlatformName(row.platform)}
	</CellButton>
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
