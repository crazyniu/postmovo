import { describe, expect, it } from 'vitest';
import { formatWatchTime } from './watch-time.ts';

describe('formatWatchTime', () => {
	it('names the largest unit, with a tenth while the hours are few', () => {
		const english = (milliseconds: number) => formatWatchTime(milliseconds, 'en-US');
		expect(
			[0, 5_000, 725_000, 3_599_000, 3_600_000, 8_280_000, 148_800_000, 541_110_000].map(english)
		).toEqual(['0s', '5s', '12m', '59m', '1h', '2.3h', '41.3h', '150h']);
	});

	it('writes it as the reader does', () => {
		expect(formatWatchTime(148_800_000, 'zh-CN')).toBe('41.3小时');
		expect(formatWatchTime(148_800_000, 'de-DE')).toBe('41,3h');
	});
});
