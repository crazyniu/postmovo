import {
	isFutureSchedule,
	isSchedulableInstant,
	workspaceScheduleFromISO,
	workspaceScheduleToISO
} from './schedule-timezone.ts';

/** Accounts that get the post at a time of their own: account ID to API instant. */
export type OwnTimes = Record<string, string>;

/** Where the queue takes a post. */
export interface QueueTimes {
	/** The post's time: the first free one. */
	first: string;
	/** The accounts whose own queue is free later. */
	own: OwnTimes;
	/** The accounts without a free time. */
	without: string[];
}

/** Every account at the next free time of its own queue. */
export function queueTimes(
	slots: readonly { social_account_id: string; at: string }[],
	accountIds: readonly string[]
): QueueTimes {
	const next = new Map(slots.map((slot) => [slot.social_account_id, slot.at]));
	const first = accountIds.flatMap((id) => next.get(id) ?? []).sort()[0] ?? '';
	return {
		first,
		own: Object.fromEntries(
			accountIds.flatMap((id) => {
				const at = next.get(id);
				return at && at !== first ? [[id, at]] : [];
			})
		),
		without: accountIds.filter((id) => !next.has(id))
	};
}

/** Read the requested slots without applying a result after its submission intent was abandoned. */
export async function readQueueTimes(
	accountIds: readonly string[],
	fetchSlots: () => Promise<readonly { social_account_id: string; at: string }[]>,
	isCurrent: () => boolean
): Promise<QueueTimes | undefined> {
	const slots = await fetchSlots();
	return isCurrent() ? queueTimes(slots, accountIds) : undefined;
}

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
