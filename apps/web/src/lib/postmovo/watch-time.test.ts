import { describe, expect, it } from 'vitest';
import { formatWatchTime } from './watch-time.ts';

describe('formatWatchTime', () => {
	it('names the two largest units', () => {
		const english = (milliseconds: number) => formatWatchTime(milliseconds, 'en-US');
		expect([0, 5_000, 725_000, 3_600_000, 3_605_000, 148_800_000].map(english)).toEqual([
			'0s',
			'5s',
			'12m 5s',
			'1h',
			'1h',
			'41h 20m'
		]);
	});

	it('writes them as the reader does', () => {
		expect(formatWatchTime(148_800_000, 'zh-CN')).toBe('41小时 20分钟');
		expect(formatWatchTime(148_800_000, 'de-DE')).toBe('41h 20 Min.');
	});
});
