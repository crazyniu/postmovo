import { describe, expect, it } from 'vitest';
import { formatWait, scoreParts } from './scorecard.ts';

describe('scorecard', () => {
	it('splits the comment score into its parts', () => {
		const score = { score: 54, comments: 4, answered: 2, response_rate: 50, active_days: 1 };
		expect(scoreParts({ ...score, median_response_minutes: 120 })).toEqual({
			rate: 0.5,
			speed: 1,
			consistency: 1 / 7
		});
		expect(scoreParts({ ...score, median_response_minutes: 36 * 60 }).speed).toBe(0.5);
		expect(scoreParts({ ...score, median_response_minutes: 3 * 24 * 60 }).speed).toBe(0);
		expect(scoreParts(score).speed).toBe(0);
	});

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
