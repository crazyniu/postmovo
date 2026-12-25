import { describe, expect, it } from 'vitest';
import {
	calendarDays,
	calendarEntries,
	monthWeeks,
	minutesInZone,
	minutesFromOffset,
	placeEntries,
	shiftAnchor,
	zonedDayStart,
	zonedInstant
} from './calendar.ts';

type FixtureRendition = {
	id: string;
	status: string;
	social_account_id: string;
	schedule_override?: string;
	published_at?: string;
	error_message?: string;
	error_retryable?: boolean;
};

describe('Publish calendar', () => {
	it('starts weeks on the workspace week start', () => {
		// Thursday Dec 18, 2026; weeks starting Monday and Sunday.
		expect(calendarDays('2026-12-18', 'week', 1)).toEqual([
			'2026-12-14',
			'2026-12-15',
			'2026-12-16',
			'2026-12-17',
			'2026-12-18',
			'2026-12-19',
			'2026-12-20'
		]);
		expect(calendarDays('2026-12-18', 'week', 0)[0]).toBe('2026-12-13');
	});

	it('shows six whole weeks for a month, from the week of the 1st', () => {
		const days = calendarDays('2026-12-18', 'month', 1);

		expect(days).toHaveLength(42);
		expect(days[0]).toBe('2026-11-30');
		expect(days.at(-1)).toBe('2027-01-10');
	});

	it('moves by weeks and months', () => {
		expect(shiftAnchor('2026-12-18', 'week', 1)).toBe('2026-12-25');
		expect(shiftAnchor('2026-12-31', 'month', 1)).toBe('2027-01-01');
		expect(shiftAnchor('2026-03-31', 'month', -1)).toBe('2026-02-01');
	});

	it('finds when a day starts in the workspace time zone', () => {
		expect(zonedDayStart('2026-12-18', 'Asia/Taipei').toISOString()).toBe(
			'2026-12-17T16:00:00.000Z'
		);
		// New York changes to daylight saving time on March 8, 2026.
		expect(zonedDayStart('2026-03-08', 'America/New_York').toISOString()).toBe(
			'2026-03-08T05:00:00.000Z'
		);
		expect(zonedDayStart('2026-03-09', 'America/New_York').toISOString()).toBe(
			'2026-03-09T04:00:00.000Z'
		);
	});

	it('places queued posts at their planned time and sent posts when they went out', () => {
		const renditions: FixtureRendition[] = [
			{
				id: 'r1',
				status: 'scheduled',
				social_account_id: 'yt',
				schedule_override: '2026-12-19T01:00:00Z'
			},
			{ id: 'r2', status: 'published', social_account_id: 'ig' },
			{ id: 'r3', status: 'draft', social_account_id: 'x' }
		];
		const days = calendarEntries({
			timeZone: 'Asia/Taipei',
			publications: [
				{
					id: 'p1',
					scheduled_at: '2026-12-18T09:00:00Z',
					actual_run_at: '2026-12-18T09:02:00Z',
					renditions
				}
			]
		});

		expect([...days.keys()].toSorted()).toEqual(['2026-12-18', '2026-12-19']);
		expect(days.get('2026-12-18')?.map((entry) => entry.at)).toEqual(['2026-12-18T09:02:00Z']);
		expect(days.get('2026-12-19')?.[0]).toMatchObject({ stage: 'planned' });
	});

	it('keeps a sent channel on the day it went out while another one still waits', () => {
		const renditions: FixtureRendition[] = [
			{
				id: 'sent',
				status: 'published',
				social_account_id: 'ig',
				published_at: '2026-12-15T09:00:30Z'
			},
			{ id: 'waiting', status: 'scheduled', social_account_id: 'yt' }
		];
		const days = calendarEntries({
			timeZone: 'UTC',
			publications: [
				{
					id: 'p1',
					status: 'scheduled',
					scheduled_at: '2026-12-17T09:00:00Z',
					actual_run_at: '2026-12-17T09:00:00Z',
					renditions
				}
			]
		});

		expect(days.get('2026-12-15')?.[0]).toMatchObject({ stage: 'out' });
		expect(days.get('2026-12-17')?.[0]).toMatchObject({ stage: 'planned' });
	});

	it('shows a post once, where it went out, whatever became of its networks', () => {
		const post = {
			id: 'p1',
			status: 'failed',
			scheduled_at: '2026-12-15T09:00:00Z',
			// Trying one again must not take the others along.
			actual_run_at: '2026-12-15T09:40:00Z',
			renditions: [
				{ id: 'broke', status: 'failed', social_account_id: 'fb' },
				{
					id: 'again',
					status: 'published',
					social_account_id: 'th',
					published_at: '2026-12-15T09:41:00Z'
				},
				{
					id: 'sent',
					status: 'published',
					social_account_id: 'ig',
					published_at: '2026-12-15T09:00:30Z'
				},
				{
					id: 'going',
					status: 'scheduled',
					social_account_id: 'x',
					error_message: 'X did not answer.'
				}
			] satisfies FixtureRendition[]
		};
		const entries = (publication: typeof post & { failure_dismissed_at?: string }) =>
			[...calendarEntries({ timeZone: 'UTC', publications: [publication] }).values()]
				.flat()
				.map(({ at, stage, renditions }) => ({ at, stage, on: renditions.map(({ id }) => id) }));

		expect(entries(post)).toEqual([
			{ at: '2026-12-15T09:00:30Z', stage: 'out', on: ['broke', 'again', 'sent', 'going'] }
		]);
		// A dismissed failure leaves the calendar, the others stay.
		expect(entries({ ...post, failure_dismissed_at: '2026-12-15T10:00:00Z' })[0].on).toEqual([
			'again',
			'sent',
			'going'
		]);
	});

	it('gives a network with its own time an entry of its own', () => {
		const days = calendarEntries({
			timeZone: 'UTC',
			publications: [
				{
					id: 'p1',
					status: 'scheduled',
					scheduled_at: '2026-12-18T09:00:00Z',
					renditions: [
						{ id: 'ig', status: 'scheduled', social_account_id: 'ig' },
						{
							id: 'yt',
							status: 'scheduled',
							social_account_id: 'yt',
							schedule_override: '2026-12-18T11:00:00Z'
						},
						{ id: 'fb', status: 'scheduled', social_account_id: 'fb' }
					]
				}
			]
		});
		const entries = days.get('2026-12-18') ?? [];

		expect(entries.map(({ renditions }) => renditions.map(({ id }) => id))).toEqual([
			['ig', 'fb'],
			['yt']
		]);
		expect(new Set(entries.map(({ key }) => key)).size).toBe(2);
	});

	it('turns a day, hour and quarter into the instant in the workspace time zone', () => {
		// 3:15 PM in Taipei on Dec 18 is 7:15 UTC.
		expect(zonedInstant('2026-12-18', 15 * 60 + 15, 'Asia/Taipei').toISOString()).toBe(
			'2026-12-18T07:15:00.000Z'
		);
		// 9:30 AM in New York on the first day of daylight saving time.
		expect(zonedInstant('2026-03-08', 9 * 60 + 30, 'America/New_York').toISOString()).toBe(
			'2026-03-08T13:30:00.000Z'
		);
		expect(minutesInZone('2026-12-18T07:15:00Z', 'Asia/Taipei')).toBe(15 * 60 + 15);
	});

	it('moves a time the clocks skip to the one after the change', () => {
		// 02:30 does not exist: New York springs forward on March 14, 2027, Berlin on March 28.
		expect(zonedInstant('2027-03-14', 150, 'America/New_York').toISOString()).toBe(
			'2027-03-14T07:30:00.000Z'
		);
		expect(zonedInstant('2027-03-28', 150, 'Europe/Berlin').toISOString()).toBe(
			'2027-03-28T01:30:00.000Z'
		);
		// Chile skips midnight, so the day starts at 01:00.
		expect(zonedDayStart('2026-09-06', 'America/Santiago').toISOString()).toBe(
			'2026-09-06T04:00:00.000Z'
		);
	});

	it('drops onto the quarter hour under the pointer', () => {
		const day = 24 * 48;
		expect(minutesFromOffset(0, day, 15)).toBe(0);
		expect(minutesFromOffset(9 * 48 + 25, day, 15)).toBe(9 * 60 + 30);
		expect(minutesFromOffset(day + 40, day, 15)).toBe(23 * 60 + 45);
		expect(minutesFromOffset(-4, day, 15)).toBe(0);
	});

	it('stands posts that would cover one another side by side', () => {
		const places = (starts: number[]) =>
			placeEntries(
				starts.map((start) => ({ item: start, start })),
				90,
				2,
				30
			).map(({ item, length, column, columns }) => [item, length, column, columns]);
		// Two that touch share the width, and a later one has it all.
		expect(places([420, 460, 700])).toEqual([
			[420, 90, 0, 2],
			[460, 90, 1, 2],
			[700, 90, 0, 1]
		]);
		// A third one takes the place that is free first and cuts it short.
		expect(places([420, 460, 480])).toEqual([
			[420, 60, 0, 2],
			[460, 90, 1, 2],
			[480, 90, 0, 2]
		]);
		// The last hour's card stands whole above midnight.
		expect(placeEntries([{ item: 'late', start: 1430 }], 90, 2, 30)[0].start).toBe(1350);
	});

	it('counts the posts that find no room beside the others', () => {
		const places = (starts: number[]) =>
			placeEntries(
				starts.map((start, item) => ({ item, start })),
				90,
				2,
				30
			).map(({ item, length, more }) => [item, length, more]);
		expect(places([540, 540, 540, 545])).toEqual([
			[0, 90, 2],
			[1, 90, 0]
		]);
		// The number stands on the last card of its place.
		expect(places([540, 540, 540, 585])).toEqual([
			[0, 45, 0],
			[1, 90, 0],
			[3, 90, 1]
		]);
	});

	it('shows a draft with a date at its date', () => {
		const days = calendarEntries({
			timeZone: 'UTC',
			publications: [
				{
					id: 'p1',
					status: 'draft',
					scheduled_at: '2026-12-18T09:00:00Z',
					renditions: [{ id: 'r1', status: 'draft', social_account_id: 'yt' }]
				}
			]
		});

		expect(days.get('2026-12-18')?.[0]).toMatchObject({
			stage: 'draft',
			at: '2026-12-18T09:00:00Z'
		});
	});

	it('shows what the filters keep, network by network', () => {
		const days = calendarEntries({
			timeZone: 'UTC',
			matches: (publication, rendition) =>
				publication.id !== 'p2' && rendition.social_account_id !== 'x',
			publications: [
				{
					id: 'p1',
					scheduled_at: '2026-12-18T09:00:00Z',
					renditions: [
						{ id: 'r1', status: 'scheduled', social_account_id: 'yt' },
						{ id: 'r2', status: 'scheduled', social_account_id: 'x' }
					]
				},
				{
					id: 'p2',
					scheduled_at: '2026-12-18T10:00:00Z',
					renditions: [{ id: 'r3', status: 'scheduled', social_account_id: 'yt' }]
				}
			]
		});

		expect(
			days
				.get('2026-12-18')
				?.map(({ publication, renditions }) => [publication.id, renditions.map(({ id }) => id)])
		).toEqual([['p1', ['r1']]]);
	});

	it('leaves out a last week that lies wholly in the next month', () => {
		// February 2026 starts on a Sunday: four weeks hold it all.
		const february = calendarDays('2026-02-10', 'month', 0);
		expect(february).toHaveLength(42);
		expect(monthWeeks(february, '2026-02-10')).toHaveLength(28);
		// December 2026 from Sunday: five weeks, the sixth is January.
		const december = monthWeeks(calendarDays('2026-12-21', 'month', 0), '2026-12-21');
		expect(december).toHaveLength(35);
		expect(december.at(-1)).toBe('2027-01-02');
	});
});
