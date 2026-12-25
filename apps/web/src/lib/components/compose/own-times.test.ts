import { describe, expect, it } from 'vitest';
import { ownTimesAhead, ownTimesInZone, ownTimesTooSoon } from './own-times.ts';

const now = Date.parse('2027-01-10T12:00:00Z');
const times = {
	over: '2027-01-10T11:59:00.000Z',
	soon: '2027-01-10T12:05:00.000Z',
	later: '2027-01-11T09:00:00.000Z'
};

describe('own times of accounts', () => {
	it('leaves out a time that is over, which the server refuses', () => {
		expect(ownTimesAhead(times, now)).toEqual({ soon: times.soon, later: times.later });
	});

	it('names the chosen accounts whose time is too soon for the random delay', () => {
		expect(ownTimesTooSoon(times, ['over', 'soon', 'later', 'none'], 10, now)).toEqual([
			'over',
			'soon'
		]);
		expect(ownTimesTooSoon(times, ['soon', 'later'], 0, now)).toEqual([]);
	});

	it('keeps the clock time when the time zone changes', () => {
		expect(ownTimesInZone({ a: '2027-01-11T01:00:00.000Z' }, 'Asia/Taipei', 'UTC')).toEqual({
			a: '2027-01-11T09:00:00.000Z'
		});
	});

	it('keeps the instant when the clock time does not exist in the new zone', () => {
		// 02:30 is skipped in New York on 14 March 2027.
		const skipped = { a: '2027-03-14T02:30:00.000Z' };
		expect(ownTimesInZone(skipped, 'UTC', 'America/New_York')).toEqual(skipped);
	});
});
