import {
	isFutureSchedule,
	isSchedulableInstant,
	workspaceScheduleFromISO,
	workspaceScheduleToISO
} from './schedule-timezone.ts';

/** Accounts that get the post at a time of their own: account ID to API instant. */
export type OwnTimes = Record<string, string>;

/** The own times the server accepts: it refuses the whole save for one that is over. */
export function ownTimesAhead(times: OwnTimes, now = Date.now()): OwnTimes {
	return Object.fromEntries(
		Object.entries(times).filter(([, time]) => isFutureSchedule(time, now))
	);
}

/** The accounts whose own time is too soon to be kept. */
export function ownTimesTooSoon(
	times: OwnTimes,
	accountIds: readonly string[],
	randomDelayMinutes: number,
	now = Date.now()
): string[] {
	return accountIds.filter(
		(id) => times[id] && !isSchedulableInstant(times[id], randomDelayMinutes, now)
	);
}

/** Reads the same clock times in another time zone, as the post's own time does. */
export function ownTimesInZone(times: OwnTimes, from: string, to: string): OwnTimes {
	return Object.fromEntries(
		Object.entries(times).map(([id, time]) => {
			const shown = workspaceScheduleFromISO(time, from);
			return [id, (shown && workspaceScheduleToISO(shown.date, shown.time, to)) || time];
		})
	);
}
