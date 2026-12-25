import { describe, expect, it } from 'vitest';
import { nextOrder, sortRows } from './sort-rows.ts';

interface Row {
	name: string;
	used?: number;
}
const rows: Row[] = [
	{ name: 'Key 10', used: 5 },
	{ name: 'key 2' },
	{ name: 'Äpfel', used: 0 },
	{ name: 'Zoo', used: 9 }
];
const name = { id: 'name', by: (row: Row) => row.name };
const used = { id: 'used', by: (row: Row) => row.used };
const names = (list: readonly Row[]) => list.map((row) => row.name);

describe('sorting a table by a column', () => {
	it('sorts words as people do', () => {
		const order = { id: 'name', down: false };
		expect(names(sortRows(rows, [name, used], order, 'en'))).toEqual([
			'Äpfel',
			'key 2',
			'Key 10',
			'Zoo'
		]);
	});

	it('leaves rows without a value last in both directions, and counts zero as a value', () => {
		const sorted = (down: boolean) => names(sortRows(rows, [name, used], { id: 'used', down }));
		expect(sorted(true)).toEqual(['Zoo', 'Key 10', 'Äpfel', 'key 2']);
		expect(sorted(false)).toEqual(['Äpfel', 'Key 10', 'Zoo', 'key 2']);
	});

	it('keeps the order of the page until a column is chosen', () => {
		expect(sortRows(rows, [name], undefined)).toBe(rows);
		expect(sortRows(rows, [name], { id: 'gone', down: true })).toBe(rows);
	});

	it('turns the order around on the second click and gives it back on the third', () => {
		const one = nextOrder(rows, used, undefined);
		expect(one).toEqual({ id: 'used', down: true });
		const two = nextOrder(rows, used, one);
		expect(two).toEqual({ id: 'used', down: false });
		expect(nextOrder(rows, used, two)).toBeUndefined();
		expect(nextOrder(rows, name, one)).toEqual({ id: 'name', down: false });
	});
});
