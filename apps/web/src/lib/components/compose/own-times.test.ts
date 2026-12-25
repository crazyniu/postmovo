import { describe, expect, it } from 'vitest';
import {
	ownTimesAhead,
	ownTimesInZone,
	ownTimesTooSoon,
	queueTimes,
	readQueueTimes
} from './own-times.ts';

const now = Date.parse('2027-01-10T12:00:00Z');
const times = {
	over: '2027-01-10T11:59:00.000Z',
	soon: '2027-01-10T12:05:00.000Z',
	later: '2027-01-11T09:00:00.000Z'
};

describe('the queue of each account', () => {
	const slots = [
		{ social_account_id: 'evening', at: '2027-01-10T18:00:00Z' },
		{ social_account_id: 'morning', at: '2027-01-10T09:00:00Z' },
		{ social_account_id: 'also-morning', at: '2027-01-10T09:00:00Z' }
	];

	it('sends the post at the first time and the later accounts at their own', () => {
		expect(queueTimes(slots, ['evening', 'morning', 'also-morning'])).toEqual({
			first: '2027-01-10T09:00:00Z',
			own: { evening: '2027-01-10T18:00:00Z' },
			without: []
		});
	});

	it('names the chosen accounts that have no free time', () => {
		expect(queueTimes(slots, ['evening', 'no-times'])).toEqual({
			first: '2027-01-10T18:00:00Z',
			own: {},
			without: ['no-times']
		});
	});
});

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

describe('reading a queue for a submitted intent', () => {
	const slots = [{ social_account_id: 'a', at: '2027-01-10T09:00:00Z' }];
	function deferred() {
		let resolve!: (value: typeof slots) => void;
		const promise = new Promise<typeof slots>((done) => (resolve = done));
		return { promise, resolve };
	}

	it('returns the prepared slots for an unchanged request', async () => {
		const response = deferred();
		const pending = readQueueTimes(
			['a'],
			() => response.promise,
			() => true
		);
		response.resolve(slots);
		expect(await pending).toEqual({ first: slots[0].at, own: {}, without: [] });
	});

	it.each(['channel', 'timing', 'workspace', 'delay', 'session'])(
		'ignores a late response after a %s change',
		async (change) => {
			const response = deferred();
			let current = 'original';
			const pending = readQueueTimes(
				['a'],
				() => response.promise,
				() => current === 'original'
			);
			current = change;
			response.resolve(slots);
			expect(await pending).toBeUndefined();
		}
	);
});
