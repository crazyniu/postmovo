<script lang="ts">
	// How each channel did: its followers, how they moved, and what went out. A
	// row narrows the page to it.
	import { withSign } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import CellButton from '../kit/cell-button.svelte';
	import DataTable from '../kit/data-table.svelte';
	import type { TableColumn } from '../kit/table.ts';
	import PlatformTile from '../platform-tile.svelte';
	import type { ChannelTotal } from './channels.ts';
	import { compact, rateText, signed } from './metrics.ts';

	let {
		rows,
		accountName,
		onpick
	}: {
		rows: readonly ChannelTotal[];
		accountName: (id: string) => string;
		/** Shows only this channel. */
		onpick: (id: string) => void;
	} = $props();

	const number = (
		id: 'followers' | 'gained' | 'posts',
		label: string,
		write: (value: number) => string
	): TableColumn<ChannelTotal> => ({
		id,
		label,
		text: (row) => (row[id] === undefined ? '–' : write(row[id])),
		by: (row) => row[id],
		end: true,
		width: '16%'
	});
	const columns: TableColumn<ChannelTotal>[] = [
		{
			id: 'channel',
			label: m.common_channel(),
			cell: channel,
			fill: true,
			by: (row) => accountName(row.id),
			min: '12rem'
		},
		number('followers', m.analytics_summary_followers(), compact),
		number('gained', m.postmovo_analytics_gained(), signed),
		{
			id: 'growth',
			label: m.postmovo_analytics_growth(),
			text: ({ growth }) =>
				growth === undefined ? '–' : withSign(growth, rateText(Math.abs(growth))),
			by: ({ growth }) => growth,
			end: true,
			width: '16%'
		},
		number('posts', m.common_posts(), compact)
	];
</script>

{#snippet channel(row: ChannelTotal)}
	<CellButton class="flex items-center gap-2" onclick={() => onpick(row.id)}>
		<PlatformTile platform={row.platform} glyph={12} class="size-4.5 rounded-sm" />
		<span class="truncate">{accountName(row.id)}</span>
	</CellButton>
{/snippet}

<DataTable
	label={m.postmovo_sidebar_channels()}
	{rows}
	{columns}
	rowId={(row) => row.id}
	rowName={(row) => accountName(row.id)}
	onopen={(row) => onpick(row.id)}
	density="compact"
	testId="insights-channels"
/>
