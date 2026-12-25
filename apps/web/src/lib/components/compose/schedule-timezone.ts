import {
	CalendarDate,
	Time,
	fromDate,
	toCalendarDateTime,
	type DateValue
} from '@internationalized/date';

const TIME_PATTERN = /^(?:[01]\d|2[0-3]):[0-5]\d$/;

export interface WorkspaceClock {
	date: CalendarDate;
	minutes: number;
}

/** Converts a workspace-local wall time into the absolute instant sent to the API. */
export function workspaceScheduleToISO(
	date: DateValue,
	time: string,
	timeZone: string,
	previousInstant?: string,
	now = Date.now(),
	randomDelayMinutes = 0
): string | undefined {
	if (!TIME_PATTERN.test(time)) return undefined;

	try {
		const [hours, minutes] = time.split(':').map(Number);
		const dateTime = toCalendarDateTime(date, new Time(hours, minutes));
		// A saved instant can be the second occurrence of a repeated wall time.
		if (previousInstant) {
			const previous = workspaceScheduleFromISO(previousInstant, timeZone);
			if (previous?.date.toString() === date.toString() && previous.time === time) {
				return new Date(previousInstant).toISOString();
			}
		}
		// A repeated wall time means its first schedulable occurrence, including random delay.
		const earliest = now + Math.max(0, randomDelayMinutes) * 60_000;
		const first = dateTime.toDate(timeZone, 'earlier');
		const instant = first.getTime() > earliest ? first : dateTime.toDate(timeZone, 'later');
		const resolved = fromDate(instant, timeZone);
		if (
			resolved.year !== date.year ||
			resolved.month !== date.month ||
			resolved.day !== date.day ||
			resolved.hour !== hours ||
			resolved.minute !== minutes
		) {
			return undefined;
		}
		return instant.toISOString();
	} catch {
		return undefined;
	}
}

export function workspaceScheduleFromISO(
	value: string,
	timeZone: string
): { date: CalendarDate; time: string } | undefined {
	const instant = new Date(value);
	if (!Number.isFinite(instant.getTime())) return undefined;

	try {
		const zoned = fromDate(instant, timeZone);
		return {
			date: new CalendarDate(zoned.year, zoned.month, zoned.day),
			time: `${zoned.hour.toString().padStart(2, '0')}:${zoned.minute.toString().padStart(2, '0')}`
		};
	} catch {
		return undefined;
	}
}

export function workspaceClock(timeZone: string, instant = new Date()): WorkspaceClock {
	let zoned: ReturnType<typeof fromDate>;
	try {
		zoned = fromDate(instant, timeZone);
	} catch {
		zoned = fromDate(instant, 'UTC');
	}
	return {
		date: new CalendarDate(zoned.year, zoned.month, zoned.day),
		minutes: zoned.hour * 60 + zoned.minute
	};
}

/** Returns the workspace-local calendar date for an absolute API instant. */
export function workspaceDateKeyFromISO(value: string, timeZone: string): string | undefined {
	return workspaceScheduleFromISO(value, timeZone)?.date.toString();
}

/** Returns true only when an API schedule instant is strictly after now. */
export function isFutureSchedule(scheduledAt: string, now = Date.now()): boolean {
	const timestamp = Date.parse(scheduledAt);
	return Number.isFinite(timestamp) && timestamp > now;
}

/**
 * Returns true when the server will accept this schedule: the random delay can
 * move a post up to that many minutes earlier, and it must still run after now.
 */
export function isSchedulableInstant(
	scheduledAt: string,
	randomDelayMinutes: number,
	now = Date.now()
): boolean {
	return isFutureSchedule(scheduledAt, now + Math.max(0, randomDelayMinutes) * 60_000);
}

const MISSED_MINUTES = 10;

/**
 * The next whole minute the server takes, for a time that was possible until a
 * few minutes ago. Undefined for a time that still works or passed long ago.
 */
export function justMissed(
	scheduledAt: string,
	randomDelayMinutes: number,
	now = Date.now()
): string | undefined {
	const earliest = now + Math.max(0, randomDelayMinutes) * 60_000;
	const late = earliest - Date.parse(scheduledAt);
	if (!(late >= 0 && late <= MISSED_MINUTES * 60_000)) return undefined;
	// Two minutes on, so that saving the post does not use the time up again.
	return new Date((Math.floor(earliest / 60_000) + 2) * 60_000).toISOString();
}

/** Moves an API instant to another workspace-local date while preserving its wall time. */
export function workspaceScheduleMoveToDate(
	value: string,
	date: DateValue,
	timeZone: string
): string | undefined {
	const source = workspaceScheduleFromISO(value, timeZone);
	if (!source) return undefined;

	const moved = workspaceScheduleToISO(date, source.time, timeZone, value);
	if (!moved) return undefined;

	const sourceInstant = new Date(value);
	const movedInstant = new Date(moved);
	movedInstant.setUTCSeconds(sourceInstant.getUTCSeconds(), sourceInstant.getUTCMilliseconds());
	return movedInstant.toISOString();
}

/** Resolves a week-calendar drop, keeping the saved instant for a drop onto the same wall time. */
export function workspaceScheduleDropToMinute(
	date: DateValue,
	minutes: number,
	timeZone: string,
	previousInstant?: string
): string | undefined {
	if (!Number.isInteger(minutes) || minutes < 0 || minutes >= 24 * 60) return undefined;
	const time = `${Math.floor(minutes / 60)
		.toString()
		.padStart(2, '0')}:${(minutes % 60).toString().padStart(2, '0')}`;
	return workspaceScheduleToISO(date, time, timeZone, previousInstant);
}

export function parseScheduleDateParam(value: string | null): CalendarDate | undefined {
	const match = value?.match(/^(\d{4})-(\d{2})-(\d{2})$/);
	if (!match) return undefined;
	const year = Number(match[1]);
	const month = Number(match[2]);
	const day = Number(match[3]);
	const parsed = new Date(year, month - 1, day);
	if (
		parsed.getFullYear() !== year ||
		parsed.getMonth() + 1 !== month ||
		parsed.getDate() !== day
	) {
		return undefined;
	}
	return new CalendarDate(year, month, day);
}
