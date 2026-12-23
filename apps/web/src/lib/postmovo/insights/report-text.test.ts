import { describe, expect, it } from 'vitest';
import { fitText, wrapText } from './report-text.ts';

// Every character is one wide, so a width is a number of characters.
const measure = (value: string) => Array.from(value).length;

describe('wrapText', () => {
	it('wraps between words and marks what is cut', () => {
		expect(wrapText(measure, 'one two three', 7, 3)).toEqual(['one two', 'three']);
		expect(wrapText(measure, 'one two three four', 7, 2)).toEqual(['one two', 'three…']);
		expect(wrapText(measure, 'one two', 7, 2)).toEqual(['one two']);
		expect(wrapText(measure, '  ', 7, 2)).toEqual([]);
	});

	it('keeps text without spaces inside the line', () => {
		expect(wrapText(measure, '今天我们发布了新的版本', 4, 3)).toEqual([
			'今天我们',
			'发布了新',
			'的版本'
		]);
		expect(wrapText(measure, '今天我们发布了新的版本', 4, 2)).toEqual(['今天我们', '发布了…']);
		for (const line of wrapText(measure, 'see https://postmovo.com/blog/a-long-title now', 12, 4)) {
			expect(measure(line)).toBeLessThanOrEqual(12);
		}
	});

	it('goes on after a long word', () => {
		expect(wrapText(measure, 'abcdefgh ij k', 6, 4)).toEqual(['abcdef', 'gh ij', 'k']);
	});
});

describe('fitText', () => {
	it('never cuts an emoji in half', () => {
		expect(fitText(measure, 'ab👍cd', 4)).toBe('ab👍…');
		expect(fitText(measure, 'ab👍cd', 3)).toBe('ab…');
		expect(fitText(measure, 'abc', 3)).toBe('abc');
	});
});
