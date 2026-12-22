import { describe, expect, it } from 'vitest';
import { fillColumns, type AuthReview } from './auth-reviews.ts';

const review = (name: string): AuthReview => ({ name, role: 'Role', quote: 'Quote' });
const channels = [
	['a', 'b', 'c'],
	['d', 'e', 'f']
];

describe('fillColumns', () => {
	it('shows only channels while there are no reviews', () => {
		expect(fillColumns([], channels)).toEqual([
			{ reviews: [], channels: ['a', 'b', 'c'] },
			{ reviews: [], channels: ['d', 'e', 'f'] }
		]);
	});

	it('deals reviews across the columns and gives up one channel for each', () => {
		const [first, second] = fillColumns([review('1'), review('2'), review('3')], channels);
		expect(first.reviews.map(({ name }) => name)).toEqual(['1', '3']);
		expect(first.channels).toEqual(['a']);
		expect(second.reviews.map(({ name }) => name)).toEqual(['2']);
		expect(second.channels).toEqual(['d', 'e']);
	});

	it('drops the channels once reviews fill the columns', () => {
		const many = Array.from({ length: 9 }, (_, index) => review(String(index)));
		expect(fillColumns(many, channels).map((column) => column.channels)).toEqual([[], []]);
		expect(fillColumns(many, channels).flatMap((column) => column.reviews)).toHaveLength(9);
	});
});
