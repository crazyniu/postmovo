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
	/** What clicking the head sorts the rows by. Only for lists that are read whole. */
	by?: (row: Row) => string | number | null | undefined;
	/** Clicking the head has the page put the highest first, or the lowest with `up`. */
	sort?: { on: boolean; up?: boolean; run: () => void };
}

/** A date from the server as a number to sort by. */
export const timeOf = (value: string | null | undefined) => (value ? Date.parse(value) : undefined);
