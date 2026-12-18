// PostMovo fork: a channel's weekly posting slots, as Buffer lays them out.

export type Slot = {
	id: string;
	local_day_of_week: number;
	local_hour: number;
	local_minute: number;
	is_active: boolean;
};

// Slots of each day, Sunday first, earliest time first.
export function slotsByDay<S extends Slot>(slots: readonly S[]): S[][] {
	const days: S[][] = [[], [], [], [], [], [], []];
	for (const slot of slots) days[slot.local_day_of_week]?.push(slot);
	for (const day of days)
		day.sort((a, b) => a.local_hour * 60 + a.local_minute - (b.local_hour * 60 + b.local_minute));
	return days;
}

// 'every', 'weekdays', 'weekends', or one day number from 0 (Sunday).
export function daysFor(choice: string): number[] {
	if (choice === 'every') return [0, 1, 2, 3, 4, 5, 6];
	if (choice === 'weekdays') return [1, 2, 3, 4, 5];
	if (choice === 'weekends') return [0, 6];
	const day = Number(choice);
	return Number.isInteger(day) && day >= 0 && day <= 6 ? [day] : [];
}

// The chosen days that do not have this time yet.
export function daysMissingTime(
	slots: readonly Slot[],
	days: readonly number[],
	hour: number,
	minute: number
): number[] {
	return days.filter(
		(day) =>
			!slots.some(
				(slot) =>
					slot.local_day_of_week === day && slot.local_hour === hour && slot.local_minute === minute
			)
	);
}

// A day is on while any of its slots is active, or when it has no slots.
export function dayIsOn(daySlots: readonly Slot[]): boolean {
	return daySlots.length === 0 || daySlots.some((slot) => slot.is_active);
}

// 12-hour clock input to a 24-hour hour.
export function to24Hour(hour12: number, pm: boolean): number {
	return (hour12 % 12) + (pm ? 12 : 0);
}
