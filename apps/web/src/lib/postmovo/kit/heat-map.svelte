<script lang="ts" generics="Cell extends { value: number }">
	// A grid of days and hours: the darker a field, the higher its number. A
	// field without a number stays empty.
	let {
		label,
		rows,
		columns,
		cellAt,
		cellLabel,
		columnLabelEvery = 3
	}: {
		label: string;
		rows: readonly string[];
		columns: readonly string[];
		cellAt: (row: number, column: number) => Cell | undefined;
		cellLabel: (cell: Cell) => string;
		/** Hours are too many to name each. */
		columnLabelEvery?: number;
	} = $props();

	const levels = 5; // As many as the legend shows.
	const cells = $derived(rows.map((_, row) => columns.map((_, column) => cellAt(row, column))));
	const highest = $derived(Math.max(0, ...cells.flat().map((cell) => cell?.value ?? 0)));
	const levelOf = (cell: Cell | undefined) =>
		cell && cell.value > 0 && highest > 0 ? Math.ceil((cell.value / highest) * levels) : 0;
</script>

<div data-slot="heat-map">
	<table aria-label={label}>
		<tbody>
			{#each rows as row, rowIndex (rowIndex)}
				<tr>
					<th scope="row">{row}</th>
					{#each columns as _, columnIndex (columnIndex)}
						{@const cell = cells[rowIndex]?.[columnIndex]}
						{@const text = cell ? cellLabel(cell) : ''}
						<td data-level={levelOf(cell)} title={text || undefined}>
							{#if text}<span class="sr-only">{text}</span>{/if}
						</td>
					{/each}
				</tr>
			{/each}
		</tbody>
		<tfoot aria-hidden="true">
			<tr>
				<td></td>
				{#each columns as column, index (index)}
					<td
						>{#if index % columnLabelEvery === 0}<span>{column}</span>{/if}</td
					>
				{/each}
			</tr>
		</tfoot>
	</table>
</div>
