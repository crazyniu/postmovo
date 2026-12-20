import { describe, expect, it } from 'vitest';
import { overLimitHighlights, overLimitStart } from './over-limit.ts';

const threads = { platform: 'threads', key: 'threads', limit: 10 };
const bluesky = { platform: 'bluesky', key: 'bluesky', limit: 300 };

describe('overLimitStart', () => {
	it('marks the text past the tightest limit it breaks', () => {
		expect(overLimitStart('0123456789abc', [bluesky, threads])).toBe(10);
		expect(overLimitHighlights('0123456789abc', [threads])).toEqual([
			{ start: 10, end: 13, class: 'rounded-sm bg-destructive/15 text-destructive' }
		]);
	});

	it('marks each line of the extra text separately', () => {
		expect(
			overLimitHighlights('012345678\nab\n\ncd', [threads]).map(({ start, end }) => [start, end])
		).toEqual([
			[10, 12],
			[14, 16]
		]);
	});

	it('marks nothing while the text fits every limit', () => {
		expect(overLimitStart('0123456789', [threads, bluesky])).toBeUndefined();
		expect(overLimitHighlights('short', [])).toEqual([]);
	});

	it('cuts between graphemes, never inside an emoji', () => {
		// Threads counts 👋🏽 as two characters: a cut by character would split
		// off the skin tone; the whole emoji goes past the limit instead.
		const text = '012345678👋🏽x';
		const start = overLimitStart(text, [threads]);
		expect(text.slice(0, start)).toBe('012345678');
	});
});
