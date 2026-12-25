<script lang="ts" generics="Row">
	// The table of every list page: a checkbox to choose rows, the columns, and
	// a "…" menu. Clicking a row opens it; its first cell holds a button that
	// does the same for the keyboard.
	import { Checkbox } from '@openpost/ui/components/checkbox';
	import { Button } from '@openpost/ui/components/button';
	import * as Table from '@openpost/ui/components/table';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import type { Snippet } from 'svelte';
	import type { MoreAction } from './actions.ts';
	import MoreMenu from './more-menu.svelte';
	import { nextOrder, sortRows, type TableOrder } from './sort-rows.ts';
	import type { TableColumn } from './table.ts';

	let {
		label,
		rows,
		columns,
		rowId,
		rowName,
		selected = $bindable([]),
		selectable = false,
		order = $bindable(),
		onopen,
		actions,
		menu,
		muted,
		density = 'default',
		empty = '',
		testId,
		rowTestId
	}: {
		/** What the table lists, for screen readers. */
		label: string;
		rows: readonly Row[];
		columns: readonly TableColumn<Row>[];
		rowId: (row: Row) => string;
		rowName: (row: Row) => string;
		selected?: string[];
		selectable?: boolean;
		/** What the rows are sorted by; a page that keeps it in its address binds it. */
		order?: TableOrder;
		onopen?: (row: Row) => void;
		actions?: (row: Row) => readonly MoreAction[];
		/** A menu of its own instead of `actions`. */
		menu?: Snippet<[Row]>;
		/** A row that needs something first is shown quieter. */
		muted?: (row: Row) => boolean;
		density?: 'default' | 'compact';
		/** Shown instead of rows when a filter leaves none. */
		empty?: string;
		testId?: string;
		rowTestId?: string;
	} = $props();

	const sorted = $derived(sortRows(rows, columns, order, getLocaleTag()));
	const directionOf = (column: TableColumn<Row>) => {
		if (column.sort?.on) return column.sort.up ? 'ascending' : 'descending';
		if (order?.id !== column.id) return undefined;
		return order.down ? 'descending' : 'ascending';
	};

	const shownIds = $derived(rows.map(rowId));
	const chosenHere = $derived(shownIds.filter((id) => selected.includes(id)));
	const everyRow = $derived(shownIds.length > 0 && chosenHere.length === shownIds.length);
	const span = $derived(columns.length + (selectable ? 1 : 0) + (actions || menu ? 1 : 0));

	// Next to columns with a width the filling one gets what they leave.
	const filling = $derived(columns.some((column) => column.width) ? '' : 'w-full');
	const sizeOf = ({ min, width }: TableColumn<Row>) =>
		[min && `min-width: ${min}`, width && `width: ${width}`].filter(Boolean).join('; ') ||
		undefined;

	function selectAll(on: boolean) {
		const others = selected.filter((id) => !shownIds.includes(id));
		selected = on ? [...others, ...shownIds] : others;
	}
	function select(id: string, on: boolean) {
		selected = on ? [...selected, id] : selected.filter((existing) => existing !== id);
	}
	// A click on a control inside the row belongs to that control.
	function open(event: MouseEvent, row: Row) {
		if (event.defaultPrevented || !(event.target instanceof Element)) return;
		if (event.target.closest('button, a, input, label, [role="menuitem"]')) return;
		onopen?.(row);
	}
</script>

<Table.Frame {density} data-testid={testId}>
	<Table.Root aria-label={label}>
		<Table.Header>
			<Table.Row>
				{#if selectable}
					<Table.Head class="w-px">
						<Checkbox
							checked={everyRow}
							indeterminate={!everyRow && chosenHere.length > 0}
							disabled={rows.length === 0}
							onCheckedChange={(on) => selectAll(on === true)}
							aria-label={m.common_select_all()}
						/>
					</Table.Head>
				{/if}
				{#each columns as column (column.id)}
					{@const direction = directionOf(column)}
					<Table.Head
						class={[column.fill && filling, column.end && 'text-end']}
						style={sizeOf(column)}
						aria-sort={direction}
					>
						{#if column.sort || column.by}
							<Button
								variant="ghost"
								size="sm"
								class={['group text-sm', column.end ? '-me-2.5' : '-ms-2.5']}
								onclick={() =>
									column.sort ? column.sort.run() : (order = nextOrder(rows, column, order))}
							>
								{column.label}
								<ThemeIcon
									role={direction
										? direction === 'descending'
											? 'arrow-down'
											: 'arrow-up'
										: 'sort'}
									class={direction
										? undefined
										: 'opacity-0 group-hover:opacity-100 group-focus-visible:opacity-100'}
								/>
							</Button>
						{:else}{column.label}{/if}
					</Table.Head>
				{/each}
				{#if actions || menu}
					<Table.Head class="w-px"><span class="sr-only">{m.common_actions()}</span></Table.Head>
				{/if}
			</Table.Row>
		</Table.Header>
		<Table.Body>
			{#each sorted as row (rowId(row))}
				{@const id = rowId(row)}
				<Table.Row
					data-testid={rowTestId}
					data-clickable={onopen ? '' : undefined}
					data-muted={muted?.(row) ? '' : undefined}
					data-state={selected.includes(id) ? 'selected' : undefined}
					onclick={onopen ? (event) => open(event, row) : undefined}
				>
					{#if selectable}
						<Table.Cell class="w-px">
							<Checkbox
								checked={selected.includes(id)}
								onCheckedChange={(on) => select(id, on === true)}
								aria-label={rowName(row)}
							/>
						</Table.Cell>
					{/if}
					{#each columns as column (column.id)}
						<Table.Cell
							class={[column.fill && [filling, 'max-w-0'], column.end && 'text-end tabular-nums']}
						>
							{#if column.cell}{@render column.cell(row)}{:else}{column.text?.(row)}{/if}
						</Table.Cell>
					{/each}
					{#if menu}
						<Table.Cell class="w-px text-end">{@render menu(row)}</Table.Cell>
					{:else if actions}
						<Table.Cell class="w-px text-end"><MoreMenu actions={actions(row)} /></Table.Cell>
					{/if}
				</Table.Row>
			{:else}
				{#if empty}
					<Table.Row>
						<Table.Cell colspan={span} class="text-center text-muted-foreground">{empty}</Table.Cell
						>
					</Table.Row>
				{/if}
			{/each}
		</Table.Body>
	</Table.Root>
</Table.Frame>
