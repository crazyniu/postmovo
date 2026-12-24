import type { Snippet } from 'svelte';

/** One column of a page's table. */
export interface TableColumn<Row> {
	id: string;
	label: string;
	cell: Snippet<[Row]>;
	/** Takes the room the other columns leave, and cuts long text. */
	fill?: boolean;
	/** Numbers stand at the end of their column. */
	end?: boolean;
}
