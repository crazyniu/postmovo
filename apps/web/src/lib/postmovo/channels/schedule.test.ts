import { describe, expect, test } from 'vitest';
import { dayIsOn, daysFor, daysMissingTime, slotsByDay, to24Hour, type Slot } from './schedule.ts';

function slot(id: string, day: number, hour: number, minute = 0, active = true): Slot {
	return { id, local_day_of_week: day, local_hour: hour, local_minute: minute, is_active: active };
}

describe('channel schedule', () => {
	test('groups slots by day in time order', () => {
		const days = slotsByDay([slot('b', 1, 18), slot('a', 1, 9, 30), slot('c', 6, 10)]);
		expect(days.map((day) => day.map((item) => item.id))).toEqual([
			[],
			['a', 'b'],
			[],
			[],
			[],
			[],
			['c']
		]);
	});

	test('adds a time only to the chosen days that lack it', () => {
		const slots = [slot('a', 1, 9), slot('b', 2, 9, 15)];
		expect(daysFor('weekdays')).toEqual([1, 2, 3, 4, 5]);
		expect(daysFor('weekends')).toEqual([0, 6]);
		expect(daysFor('3')).toEqual([3]);
		expect(daysMissingTime(slots, daysFor('weekdays'), 9, 0)).toEqual([2, 3, 4, 5]);
	});

	test('a day is off only when every slot of it is paused', () => {
		expect(dayIsOn([])).toBe(true);
		expect(dayIsOn([slot('a', 1, 9, 0, false), slot('b', 1, 10)])).toBe(true);
		expect(dayIsOn([slot('a', 1, 9, 0, false)])).toBe(false);
	});

	test('reads the 12-hour clock', () => {
		expect(to24Hour(12, false)).toBe(0);
		expect(to24Hour(12, true)).toBe(12);
		expect(to24Hour(8, true)).toBe(20);
		expect(to24Hour(8, false)).toBe(8);
	});
});
