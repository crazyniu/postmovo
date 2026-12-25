<script lang="ts">
	// How many comments each channel got and how they were answered. A row
	// narrows the page to it.
	import type { components } from '#lib/api/types.js';
	import { m } from '#lib/paraglide/messages.js';
	import CellButton from '../kit/cell-button.svelte';
	import DataTable from '../kit/data-table.svelte';
	import type { TableColumn } from '../kit/table.ts';
	import PlatformTile from '../platform-tile.svelte';
	import { formatWait } from '../scorecard/scorecard.ts';
	import { inboxNumber, type InboxKey } from './inbox-numbers.ts';
	import { compact, rateText } from './metrics.ts';

	type Row = components['schemas']['InboxChannel'];
	let {
		rows,
		channelOf,
		onpick
	}: {
		rows: readonly Row[];
		channelOf: (id: string) => { name: string; platform: string };
		/** Shows only this channel. */
		onpick: (id: string) => void;
	} = $props();

	const number = (key: InboxKey, label: string): TableColumn<Row> => ({
		id: key,
		label,
		text: (row) => (key === 'rate' ? rateText : compact)(inboxNumber(row, key) ?? 0),
		by: (row) => inboxNumber(row, key),
		end: true,
		width: '14%'
	});
	const columns: TableColumn<Row>[] = [
		{
			id: 'channel',
			label: m.common_channel(),
			cell: channel,
			fill: true,
			by: (row) => channelOf(row.account_id).name,
			min: '12rem'
		},
		number('received', m.postmovo_analytics_received()),
		number('replied', m.postmovo_analytics_replied()),
		number('waiting', m.postmovo_community_unanswered()),
		number('rate', m.postmovo_analytics_response_rate()),
		{
			id: 'median',
			label: m.postmovo_analytics_response_median(),
			text: ({ median_response_minutes: median }) =>
				median === undefined ? '–' : formatWait(median),
			by: (row) => row.median_response_minutes,
			end: true,
			width: '18%'
		}
	];
</script>

{#snippet channel(row: Row)}
	{@const { name, platform } = channelOf(row.account_id)}
	<CellButton class="flex items-center gap-2" onclick={() => onpick(row.account_id)}>
		<PlatformTile {platform} glyph={12} class="size-4.5 rounded-sm" />
		<span class="truncate">{name}</span>
	</CellButton>
{/snippet}

<DataTable
	label={m.postmovo_sidebar_channels()}
	{rows}
	{columns}
	rowId={(row) => row.account_id}
	rowName={(row) => channelOf(row.account_id).name}
	onopen={(row) => onpick(row.account_id)}
	density="compact"
	testId="inbox-channels"
/>
