<script lang="ts">
	// The Posts page as a table: one line for each post with its networks, date,
	// state and numbers. A number no network has reported shows as a dash.
	import CellButton from '#lib/postmovo/kit/cell-button.svelte';
	import { Badge } from '@openpost/ui/components/badge';
	import { Button } from '@openpost/ui/components/button';
	import ObjectActionsMenu from '#lib/components/object-actions-menu.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import DataTable from '../kit/data-table.svelte';
	import type { TableColumn } from '../kit/table.ts';
	import { numberLabels, shortNumber } from './number-labels.ts';
	import type { PostCommands } from './post-commands.svelte.ts';
	import { tableKeys, type PostNumbers } from './post-numbers.ts';
	import PostNetworks from './post-networks.svelte';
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
	<div class="flex items-center gap-2">
		<PostPicture publication={row.publication} size={24} name={shortName(textOf(row))} />
		<CellButton class="flex flex-1 items-center gap-2" onclick={() => onopen(row.publication)}>
			<span dir="auto" class="min-w-0 flex-1 truncate">{textOf(row)}</span>
			{#if row.error || row.warning}
				<span
					class={[
						'max-w-1/2 shrink-0 truncate',
						row.error ? 'text-destructive' : 'text-warning-foreground'
					]}>{row.error || row.warning}</span
				>
			{/if}
		</CellButton>
	</div>
{/snippet}
{#snippet platforms(row: Row)}<PostNetworks channels={row.channels} />{/snippet}
{#snippet date(row: Row)}
	{#if row.at}
		<span class="whitespace-nowrap"
			>{formatDay(row.at)}
			<span class="text-muted-foreground">{formatTime(row.at)}</span></span
		>
	{:else}–{/if}
{/snippet}
{#snippet status(row: Row)}
	{@const step = commands.next(row.publication)}
	<span class="flex items-center gap-1.5">
		<Badge variant={row.tone}>{row.status}</Badge>
		{#if step}
			<Button
				variant="outline"
				size="xs"
				disabled={commands.busy !== ''}
				onclick={step.run}
				data-testid="post-step">{step.label}</Button
			>
		{/if}
	</span>
{/snippet}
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
