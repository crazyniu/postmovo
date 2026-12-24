import { describe, expect, it } from 'vitest';
import { formatWait } from './scorecard.ts';

describe('scorecard', () => {
	it('formats a wait in its two largest units', () => {
		expect([0, 45, 60, 190, 1440, 1680].map(formatWait)).toEqual([
			'0m',
			'45m',
			'1h',
			'3h 10m',
			'1d',
			'1d 4h'
		]);
	});
});
