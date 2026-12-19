import { describe, expect, it } from 'vitest';
import { formatWait, hasStreakHistory, scoreParts, streakState, weekEndDay } from './scorecard.ts';

const week = (week_start: string, sent: number) => ({ week_start, sent });

describe('scorecard', () => {
	it('shows the streak once anything was sent', () => {
		const empty = { weeks: 0, on_track: false, this_week: 0, history: [week('2026-12-14', 0)] };
		expect(hasStreakHistory(empty)).toBe(false);
		expect(
			hasStreakHistory({ ...empty, history: [week('2026-12-07', 2), week('2026-12-14', 0)] })
		).toBe(true);
		expect(hasStreakHistory(undefined)).toBe(false);
	});

	it('says what keeps the streak going', () => {
		const base = { this_week: 0, history: [] };
		expect(streakState({ ...base, weeks: 3, on_track: true })).toBe('on-track');
		expect(streakState({ ...base, weeks: 3, on_track: false })).toBe('at-risk');
		expect(streakState({ ...base, weeks: 0, on_track: false })).toBe('start');
	});

	it('names the last day of the week', () => {
		expect(weekEndDay('2026-12-14', 'en')).toBe('Sunday');
		expect(weekEndDay('2026-12-13', 'en')).toBe('Saturday');
	});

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
