import type { Snippet } from 'svelte';

/** One column of a page's table. */
export interface TableColumn<Row> {
	id: string;
	label: string;
	cell?: Snippet<[Row]>;
	/** Plain words or a number, where a cell needs nothing else. */
	text?: (row: Row) => string;
	/** Takes the room the other columns leave, and cuts long text. */
	fill?: boolean;
	/** The least it keeps in a narrow window, where the table scrolls sideways. */
	min?: string;
	/** Its part of the table, as "12%", so columns of numbers stand evenly. */
	width?: string;
	/** Numbers stand at the end of their column. */
	end?: boolean;
	/** Clicking the head puts the highest first. */
	sort?: { on: boolean; run: () => void };
}
