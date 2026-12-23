import { describe, expect, it } from 'vitest';
import { parseNaturalScheduleInput } from './schedule-language';

describe('relative dates with an explicit publish time', () => {
	it.each([
		['in 2 days at 11am', 'UTC', '2026-12-15', '11:00'],
		['in 1 week at 14:30', 'Asia/Tokyo', '2026-12-21', '14:30'],
		['in 2 days at noon', 'UTC', '2026-12-15', '12:00']
	])('keeps the entire offset for %s in %s', (input, zone, date, time) => {
		const actual = parseNaturalScheduleInput(input, new Date('2026-12-13T16:30:00Z'), zone);
		expect(actual?.date.toString()).toBe(date);
		expect(actual?.time).toBe(time);
	});
	it('never treats an invalid offset as a standalone clock time', () => {
		expect(parseNaturalScheduleInput('in 2 days at 26:00')).toBeNull();
	});
	it.each([
		['tonight at 9', '2026-12-13', '21:00'],
		['tomorrow evening', '2026-12-14', '20:00'],
		['friday at 3 in the afternoon', '2026-12-18', '15:00'],
		['the day after tomorrow at 9am', '2026-12-15', '09:00'],
		['25 dec at 9am', '2026-12-25', '09:00'],
		['december 25th at 9am', '2026-12-25', '09:00'],
		['next week monday 10:00', '2026-12-14', '10:00'],
		['friday 1 jan at 9am', '2027-01-01', '09:00'],
		['tonight at 12am', '2026-12-14', '00:00'],
		['dec 25 in the evening', '2026-12-25', '20:00'],
		['9am', '2026-12-14', '09:00']
	])('reads the day and the half of the day in "%s"', (input, date, time) => {
		const actual = parseNaturalScheduleInput(input, new Date('2026-12-13T16:30:00Z'), 'UTC');
		expect(actual?.date.toString()).toBe(date);
		expect(actual?.time).toBe(time);
	});
	it.each([
		'christmas at 9am',
		'tomorow at 9am',
		'version 2',
		'tomorrow at 26:00',
		'dec 25 at 26:00',
		'12/25 at 26:00',
		'tonight at 12',
		'tonight at 1:30',
		'friday evening at 12'
	])('does not schedule "%s" by the number alone', (input) => {
		expect(parseNaturalScheduleInput(input, new Date('2026-12-13T16:30:00Z'), 'UTC')).toBeNull();
	});
});
