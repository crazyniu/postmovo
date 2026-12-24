<script lang="ts">
	// The Posts page as a table: one line for each post with its networks, date,
	// state and numbers. A number no network has reported shows as a dash.
	import { Badge } from '@openpost/ui/components/badge';
	import ObjectActionsMenu from '#lib/components/object-actions-menu.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import DataTable from '../kit/data-table.svelte';
	import type { TableColumn } from '../kit/table.ts';
	import PlatformTile from '../platform-tile.svelte';
	import { numberLabels, shortNumber } from './number-labels.ts';
	import type { PostCommands } from './post-commands.svelte.ts';
	import { tableKeys, type PostNumbers } from './post-numbers.ts';
	import PostPicture from './post-picture.svelte';
	import { excerptText, sharedTitle, shortName } from './post-title.ts';
	import type { PostRow } from './post-views.ts';
	import type { Publication } from './queue.ts';

	type Row = PostRow<Publication>;
	let {
		rows,
		numbersOf,
		formatDay,
		formatTime,
		selectable,
		selected = $bindable([]),
		commands,
		onopen
	}: {
		rows: readonly Row[];
		/** A post's summed numbers, or undefined while they are not read. */
		numbersOf: (publication: Publication) => PostNumbers | undefined;
		formatDay: (at: string) => string;
		formatTime: (at: string) => string;
		selectable: boolean;
		selected?: string[];
		commands: PostCommands;
		onopen: (publication: Publication) => void;
	} = $props();

	const shown = 5;
	const textOf = (row: Row) =>
		sharedTitle(row.publication) || excerptText(row.publication) || m.common_untitled_post();
	const columns: TableColumn<Row>[] = [
		{
			id: 'content',
			label: m.settings_instance_content(),
			cell: content,
			fill: true,
			min: '18rem'
		},
		{ id: 'platforms', label: m.calendar_platform_filter(), cell: platforms },
		{ id: 'date', label: m.workflows_date_only(), cell: date },
		{ id: 'status', label: m.common_status(), cell: status },
		...tableKeys.map((key) => ({
			id: key,
			label: numberLabels[key].label(),
			text: (row: Row) => shortNumber(numbersOf(row.publication), key),
			end: true
		}))
	];
</script>

{#snippet content(row: Row)}
	<button
		type="button"
		class="flex w-full min-w-0 items-center gap-2 rounded-sm text-start focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
		onclick={() => onopen(row.publication)}
	>
		<PostPicture publication={row.publication} size={24} />
		<span dir="auto" class="min-w-0 flex-1 truncate">{textOf(row)}</span>
		{#if row.error || row.warning}
			<span
				class={[
					'max-w-1/2 shrink-0 truncate',
					row.error ? 'text-destructive' : 'text-warning-foreground'
				]}>{row.error || row.warning}</span
			>
		{/if}
	</button>
{/snippet}
{#snippet platforms(row: Row)}
	<span class="flex items-center gap-1">
		{#each row.channels.slice(0, shown) as channel (channel.id)}
			<span title={channel.name}
				><PlatformTile platform={channel.platform} glyph={11} class="size-4.5 rounded-sm" /></span
			>
		{:else}–{/each}
		{#if row.channels.length > shown}
			<span class="text-muted-foreground tabular-nums">+{row.channels.length - shown}</span>
		{/if}
		<span class="sr-only">{row.channels.map((channel) => channel.name).join(', ')}</span>
	</span>
{/snippet}
{#snippet date(row: Row)}
	{#if row.at}
		<span class="whitespace-nowrap"
			>{formatDay(row.at)}
			<span class="text-muted-foreground">{formatTime(row.at)}</span></span
		>
	{:else}–{/if}
{/snippet}
{#snippet status(row: Row)}<Badge tone={row.tone}>{row.status}</Badge>{/snippet}
{#snippet menu(row: Row)}
	<ObjectActionsMenu
		label={m.publication_menu_actions_for({ title: shortName(textOf(row)) })}
		entries={commands.menu(row.publication)}
	/>
{/snippet}

<DataTable
	label={m.common_posts()}
	{rows}
	{columns}
	rowId={(row) => row.publication.id}
	rowName={textOf}
	{selectable}
	bind:selected
	onopen={(row) => onopen(row.publication)}
	{menu}
	density="compact"
	testId="posts-table"
	rowTestId="posts-table-row"
/>
