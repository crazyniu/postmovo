import type { TableColumn } from './table.ts';

/** What a table is sorted by, and whether the highest comes first. */
export interface TableOrder {
	id: string;
	down: boolean;
}

type Sortable<Row> = Pick<TableColumn<Row>, 'id' | 'by'>;

type SortValue = string | number | null | undefined;
const isNumber = (value: SortValue): value is number => Number.isFinite(value);
const isEmpty = (value: SortValue) => !value && value !== 0;

/** The rows in the order chosen; those without a value stand last either way. */
export function sortRows<Row>(
	rows: readonly Row[],
	columns: readonly Sortable<Row>[],
	order: TableOrder | undefined,
	locale?: string
): readonly Row[] {
	const by = order && columns.find((column) => column.id === order.id)?.by;
	if (!order || !by) return rows;
	const words = new Intl.Collator(locale, { numeric: true, sensitivity: 'base' });
	const keyed = rows.map((row) => ({ row, key: by(row) }));
	return keyed
		.toSorted((left, right) => {
			if (isEmpty(left.key) || isEmpty(right.key))
				return Number(isEmpty(left.key)) - Number(isEmpty(right.key));
			const difference =
				isNumber(left.key) && isNumber(right.key)
					? left.key - right.key
					: words.compare(String(left.key), String(right.key));
			return order.down ? -difference : difference;
		})
		.map(({ row }) => row);
}

/**
 * The order after a click on a column's head: numbers and dates start with the
 * highest, words with A; the second click turns it around, the third gives the
 * page's own order back.
 */
export function nextOrder<Row>(
	rows: readonly Row[],
	column: Sortable<Row>,
	order: TableOrder | undefined
): TableOrder | undefined {
	const first = rows.map((row) => column.by?.(row)).find((value) => !isEmpty(value));
	const down = isNumber(first);
	if (order?.id !== column.id) return { id: column.id, down };
	return order.down === down ? { id: column.id, down: !down } : undefined;
}
