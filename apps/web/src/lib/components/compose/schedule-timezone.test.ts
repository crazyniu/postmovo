import { CalendarDate } from '@internationalized/date';
import { describe, expect, it } from 'vitest';
import {
	isSchedulableInstant,
	justMissed,
	workspaceScheduleDropToMinute,
	workspaceScheduleFromISO,
	workspaceScheduleMoveToDate,
	workspaceScheduleToISO
} from './schedule-timezone';

describe('preserving a post’s saved schedule', () => {
	it.each([
		['2027-11-07T05:30:00.000Z', 'America/New_York'],
		['2027-11-07T06:30:00.000Z', 'America/New_York'],
		['2027-10-31T00:30:00.000Z', 'Europe/Berlin'],
		['2027-10-31T01:30:00.000Z', 'Europe/Berlin'],
		['2027-11-08T06:30:15.000Z', 'America/New_York']
	])('keeps %s when editing post text in %s', (instant, zone) => {
		const schedule = workspaceScheduleFromISO(instant, zone)!;
		expect(workspaceScheduleToISO(schedule.date, schedule.time, zone, instant)).toBe(instant);
	});

	it('uses the new instant when the chosen date, time or zone changes', () => {
		const zone = 'America/New_York';
		const previous = '2027-11-07T06:30:00.000Z';
		const date = new CalendarDate(2027, 11, 7);
		expect(workspaceScheduleToISO(date, '02:30', zone, previous)).toBe('2027-11-07T07:30:00.000Z');
		expect(workspaceScheduleToISO(date.add({ days: 1 }), '01:30', zone, previous)).toBe(
			'2027-11-08T06:30:00.000Z'
		);
		const now = Date.parse('2027-11-01T00:00:00Z');
		expect(workspaceScheduleToISO(date, '01:30', 'America/Los_Angeles', previous, now)).toBe(
			'2027-11-07T08:30:00.000Z'
		);
	});

	it('keeps the earlier occurrence for a new schedule and rejects missing wall times', () => {
		const zone = 'America/New_York';
		const date = new CalendarDate(2027, 11, 7);
		const now = Date.parse('2027-11-07T05:29:00Z');
		for (const previous of [undefined, 'invalid']) {
			expect(workspaceScheduleToISO(date, '01:30', zone, previous, now)).toBe(
				'2027-11-07T05:30:00.000Z'
			);
		}
		expect(workspaceScheduleToISO(new CalendarDate(2027, 3, 14), '02:30', zone)).toBeUndefined();
	});
});

describe('dropping a post onto a calendar day', () => {
	it.each([
		['2027-11-07T06:30:15.400Z', 'America/New_York'],
		['2027-10-31T01:30:15.400Z', 'Europe/Berlin']
	])('keeps the saved instant %s when dropped back onto its own day in %s', (instant, zone) => {
		const schedule = workspaceScheduleFromISO(instant, zone)!;
		expect(workspaceScheduleMoveToDate(instant, schedule.date, zone)).toBe(instant);
	});
	it('moves to a different day with the original seconds', () => {
		expect(
			workspaceScheduleMoveToDate(
				'2027-11-07T06:30:15.400Z',
				new CalendarDate(2027, 11, 8),
				'America/New_York'
			)
		).toBe('2027-11-08T06:30:15.400Z');
	});
});

describe('dropping a post onto a calendar week time', () => {
	it.each([
		['2027-11-07T06:30:15.400Z', 'America/New_York'],
		['2027-10-31T01:30:15.400Z', 'Europe/Berlin'],
		['2027-11-07T05:30:00.000Z', 'America/New_York']
	])('keeps the saved instant %s at its existing quarter hour in %s', (instant, zone) => {
		const schedule = workspaceScheduleFromISO(instant, zone)!;
		const [hour, minute] = schedule.time.split(':').map(Number);
		expect(workspaceScheduleDropToMinute(schedule.date, hour * 60 + minute, zone, instant)).toBe(
			instant
		);
	});
	it('honours a real change in date or time', () => {
		const previous = '2027-11-07T06:30:15.400Z';
		const zone = 'America/New_York';
		expect(workspaceScheduleDropToMinute(new CalendarDate(2027, 11, 7), 150, zone, previous)).toBe(
			'2027-11-07T07:30:00.000Z'
		);
		expect(workspaceScheduleDropToMinute(new CalendarDate(2027, 11, 8), 90, zone, previous)).toBe(
			'2027-11-08T06:30:00.000Z'
		);
	});
	it('rejects missing wall times and invalid minutes', () => {
		const date = new CalendarDate(2027, 3, 14);
		expect(workspaceScheduleDropToMinute(date, 150, 'America/New_York')).toBeUndefined();
		expect(workspaceScheduleDropToMinute(date, 1440, 'America/New_York')).toBeUndefined();
	});
});

describe('a time that passed while the post was being finished', () => {
	const now = Date.parse('2027-03-14T09:03:20.000Z');

	it.each([0, 15])('moves to one the server takes, with a random delay of %i minutes', (delay) => {
		const chosen = new Date(now + delay * 60_000 - 3 * 60_000).toISOString();
		const next = justMissed(chosen, delay, now);
		expect(next && isSchedulableInstant(next, delay, now)).toBe(true);
	});
	it('stays ahead when the clocks repeat the hour', () => {
		const zone = 'America/New_York';
		const saved = '2027-11-07T06:09:00.000Z';
		const now = Date.parse('2027-11-07T06:10:00Z');
		const next = justMissed(saved, 0, now)!;
		const { date, time } = workspaceScheduleFromISO(next, zone)!;
		expect(time).toBe('01:12');
		expect(workspaceScheduleToISO(date, time, zone, saved, now)).toBe(next);
	});
	it('keeps catch-up schedulable when random delay reaches the second occurrence', () => {
		const zone = 'America/New_York';
		const saved = '2027-11-07T06:29:00.000Z';
		const now = Date.parse('2027-11-07T05:30:00Z');
		const delay = 60;
		const next = justMissed(saved, delay, now)!;
		const { date, time } = workspaceScheduleFromISO(next, zone)!;
		const actual = workspaceScheduleToISO(date, time, zone, saved, now, delay);
		expect(actual).toBe(next);
		expect(isSchedulableInstant(actual!, delay, now)).toBe(true);
	});
	it('keeps a saved second occurrence and uses an available first occurrence', () => {
		const zone = 'America/New_York';
		const saved = '2027-11-07T06:30:00.000Z';
		const now = Date.parse('2027-11-07T05:00:00Z');
		const { date, time } = workspaceScheduleFromISO(saved, zone)!;
		expect(workspaceScheduleToISO(date, time, zone, saved, now, 60)).toBe(saved);
		expect(workspaceScheduleToISO(date, time, zone, undefined, now, 15)).toBe(
			'2027-11-07T05:30:00.000Z'
		);
	});
	it('leaves a possible time alone, and never revives one long gone', () => {
		expect(justMissed('2027-03-14T09:04:00.000Z', 0, now)).toBeUndefined();
		expect(justMissed('2027-03-14T08:50:00.000Z', 0, now)).toBeUndefined();
	});
});
