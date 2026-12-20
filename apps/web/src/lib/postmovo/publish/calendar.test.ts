import { describe, expect, it } from 'vitest';
import {
	calendarDays,
	calendarEntries,
	hourInZone,
	quarterFromOffset,
	renditionTitle,
	shiftAnchor,
	zonedDayStart,
	zonedInstant
} from './calendar.ts';

type FixtureRendition = {
	id: string;
	status: string;
	social_account_id: string;
	schedule_override?: string;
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

	it('moves by days, weeks and months', () => {
		expect(calendarDays('2026-12-18', 'day', 1)).toEqual(['2026-12-18']);
		expect(shiftAnchor('2026-12-31', 'day', 1)).toBe('2027-01-01');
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
			],
			slots: [{ social_account_id: 'yt', at: '2026-12-18T10:00:00Z' }]
		});

		expect([...days.keys()].toSorted()).toEqual(['2026-12-18', '2026-12-19']);
		expect(days.get('2026-12-18')?.map((entry) => [entry.kind, entry.at])).toEqual([
			['post', '2026-12-18T09:02:00Z'],
			['slot', '2026-12-18T10:00:00Z']
		]);
		expect(days.get('2026-12-19')?.[0]).toMatchObject({ kind: 'post', status: 'queued' });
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
		expect(hourInZone('2026-12-18T07:15:00Z', 'Asia/Taipei')).toBe(15);
	});

	it('drops onto the quarter hour under the pointer', () => {
		expect(quarterFromOffset(0, 80)).toBe(0);
		expect(quarterFromOffset(25, 80)).toBe(1);
		expect(quarterFromOffset(79, 80)).toBe(3);
		expect(quarterFromOffset(120, 80)).toBe(3);
		expect(quarterFromOffset(-4, 80)).toBe(0);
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
			],
			slots: []
		});

		expect(days.get('2026-12-18')?.[0]).toMatchObject({
			kind: 'post',
			status: 'draft',
			at: '2026-12-18T09:00:00Z'
		});
	});

	it('shows only the chosen channels and the posts the other filters keep', () => {
		const days = calendarEntries({
			timeZone: 'UTC',
			channels: ['yt', 'ig'],
			matches: (publication) => publication.id !== 'p2',
			publications: [
				{
					id: 'p1',
					scheduled_at: '2026-12-18T09:00:00Z',
					renditions: [
						{ id: 'r1', status: 'scheduled', social_account_id: 'yt' },
						{ id: 'r2', status: 'scheduled', social_account_id: 'ig' },
						{ id: 'r3', status: 'scheduled', social_account_id: 'x' }
					]
				},
				{
					id: 'p2',
					scheduled_at: '2026-12-18T10:00:00Z',
					renditions: [{ id: 'r4', status: 'scheduled', social_account_id: 'yt' }]
				}
			],
			slots: [
				{ social_account_id: 'x', at: '2026-12-18T11:00:00Z' },
				{ social_account_id: 'ig', at: '2026-12-18T12:00:00Z' }
			]
		});

		expect(days.get('2026-12-18')?.map((entry) => entry.key)).toEqual([
			'p1:r1',
			'p1:r2',
			'slot:ig:2026-12-18T12:00:00Z'
		]);
	});

	it('shows only the chosen state', () => {
		const days = calendarEntries({
			timeZone: 'UTC',
			status: 'published',
			publications: [
				{
					id: 'p1',
					scheduled_at: '2026-12-18T09:00:00Z',
					renditions: [
						{ id: 'r1', status: 'scheduled', social_account_id: 'yt' },
						{ id: 'r2', status: 'published', social_account_id: 'yt' }
					]
				}
			],
			slots: []
		});

		expect(days.get('2026-12-18')?.map((entry) => entry.key)).toEqual(['p1:r2']);
	});

	it('heads a card with the video title, else nothing', () => {
		expect(renditionTitle({ title: ' Level 20 ', segments: [] })).toBe('Level 20');
		expect(renditionTitle({ title: '', segments: [{ title: '' }, { title: 'Second' }] })).toBe(
			'Second'
		);
		expect(renditionTitle({ segments: null })).toBe('');
	});
});
