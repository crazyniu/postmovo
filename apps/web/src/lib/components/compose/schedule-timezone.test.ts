import { CalendarDate } from '@internationalized/date';
import { describe, expect, it } from 'vitest';
import {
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
		expect(workspaceScheduleToISO(date, '01:30', 'America/Los_Angeles', previous)).toBe(
			'2027-11-07T08:30:00.000Z'
		);
	});

	it('keeps the earlier occurrence for a new schedule and rejects missing wall times', () => {
		const zone = 'America/New_York';
		const date = new CalendarDate(2027, 11, 7);
		expect(workspaceScheduleToISO(date, '01:30', zone)).toBe('2027-11-07T05:30:00.000Z');
		expect(workspaceScheduleToISO(date, '01:30', zone, 'invalid')).toBe('2027-11-07T05:30:00.000Z');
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
