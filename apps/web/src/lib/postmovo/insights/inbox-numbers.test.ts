import { describe, expect, it } from 'vitest';
import { inboxNumber, inboxOverTime, inboxStep, responseSpans } from './inbox-numbers.ts';

describe('how comments were answered', () => {
	it('counts what waits and rates the rest', () => {
		const counts = { received: 8, replied: 3, answered: 6 };
		expect(inboxNumber(counts, 'replied')).toBe(3);
		expect(inboxNumber(counts, 'waiting')).toBe(2);
		expect(inboxNumber(counts, 'rate')).toBe(75);
		expect(inboxNumber({ received: 0, replied: 0, answered: 0 }, 'rate')).toBeNull();
	});

	it('adds up the days of a step and keeps the empty ones', () => {
		const range = { start: '2026-10-01', end: '2026-10-21' };
		const day = (date: string, received: number) => ({ date, received, replied: 1, answered: 1 });
		const steps = inboxOverTime(
			[day('2026-10-02', 2), day('2026-10-07', 3), day('2026-10-20', 1)],
			range,
			'week'
		);
		expect(steps.map(({ start, total }) => [start, total.received, total.replied])).toEqual([
			['2026-10-01', 5, 2],
			['2026-10-08', 0, 0],
			['2026-10-15', 1, 1]
		]);
	});

	it('goes day by day for up to a month', () => {
		expect(inboxStep({ start: '2026-10-01', end: '2026-10-31' })).toBe('day');
		expect(inboxStep({ start: '2026-10-01', end: '2026-11-30' })).toBe('week');
	});

	it('names the time each step of answers covers', () => {
		const times = [
			{ hours: 1, replies: 4 },
			{ hours: 4, replies: 0 },
			{ hours: 0, replies: 2 }
		];
		expect(responseSpans(times)).toEqual([
			{ from: 0, to: 1, replies: 4 },
			{ from: 1, to: 4, replies: 0 },
			{ from: 4, to: undefined, replies: 2 }
		]);
	});
});
