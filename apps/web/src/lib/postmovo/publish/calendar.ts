// PostMovo fork: the Publish calendar. Month, week and day grids in the
// workspace time zone: one entry per post with the networks it goes to.
import { offNetwork } from './network-deletion.ts';
import {
	dayInZone,
	postText,
	renditionSentTime,
	renditionTime,
	type FreeSlot,
	type Publication,
	type Rendition
} from './queue.ts';
import type { ChannelSelection } from './channel-filter.ts';

export type CalendarMode = 'day' | 'week' | 'month';
export type CalendarStatus = 'queued' | 'draft' | 'published' | 'failed';
export type CalendarFilter = 'all' | CalendarStatus;
type CalendarRendition = Pick<
	Rendition,
	'id' | 'status' | 'social_account_id' | 'schedule_override' | 'published_at'
>;
type CalendarPublication<R extends CalendarRendition> = {
	id: string;
	status?: string;
	scheduled_at?: string;
	actual_run_at?: string;
	failure_dismissed_at?: string;
	renditions?: R[] | null;
};
export type CalendarPost<P = Publication, R = Rendition> = {
	kind: 'post';
	key: string;
	at: string;
	status: CalendarStatus;
	publication: P;
	rendition: R;
};
// A post on the calendar with every channel it reaches at that moment.
export type CalendarGroup<P = Publication, R = Rendition> = CalendarPost<P, R> & {
	renditions: R[];
};
export type CalendarSlot = { kind: 'slot'; key: string; at: string; accountId: string };
export type CalendarEntry<P = Publication, R = Rendition> = CalendarPost<P, R> | CalendarSlot;

const dayMs = 86_400_000;

export function inChannels(channels: ChannelSelection | undefined, accountId: string): boolean {
	return !channels || channels.includes(accountId);
}

function dayDate(day: string) {
	return new Date(`${day}T00:00:00Z`);
}

export function addDays(day: string, count: number): string {
	return new Date(dayDate(day).getTime() + count * dayMs).toISOString().slice(0, 10);
}

// The instant a wall-clock time of a calendar day happens in a time zone,
// minutes counted from midnight.
export function zonedInstant(day: string, minutes: number, timeZone: string): Date {
	const parts = (at: Date) => {
		const values = new Intl.DateTimeFormat('en-US', {
			timeZone,
			hourCycle: 'h23',
			year: 'numeric',
			month: '2-digit',
			day: '2-digit',
			hour: '2-digit',
			minute: '2-digit',
			second: '2-digit'
		}).formatToParts(at);
		const part = (type: string) => Number(values.find((item) => item.type === type)?.value);
		return Date.UTC(
			part('year'),
			part('month') - 1,
			part('day'),
			part('hour'),
			part('minute'),
			part('second')
		);
	};
	const wall = dayDate(day).getTime() + minutes * 60_000;
	// Two passes settle times next to a daylight-saving change. A time the
	// clocks skip becomes the one as far after the change.
	let guess = wall - (parts(new Date(wall)) - wall);
	guess = guess - (parts(new Date(guess)) - wall);
	return new Date(guess + Math.max(0, wall - parts(new Date(guess))));
}

// The instant a calendar day starts in a time zone.
export function zonedDayStart(day: string, timeZone: string): Date {
	return zonedInstant(day, 0, timeZone);
}

// The hour of the day (0-23) an instant falls in, in a time zone.
export function hourInZone(at: string, timeZone: string): number {
	const hour = new Intl.DateTimeFormat('en-GB', {
		timeZone,
		hour: '2-digit',
		hourCycle: 'h23'
	}).format(new Date(at));
	return Number(hour);
}

// The days a view shows around a day: the day itself, its week from the week
// start (0 Sunday … 6 Saturday), or six whole weeks around its month.
export function calendarDays(anchor: string, mode: CalendarMode, weekStartsOn: number): string[] {
	if (mode === 'day') return [anchor];
	const first = mode === 'week' ? anchor : `${anchor.slice(0, 8)}01`;
	const lead = (dayDate(first).getUTCDay() - weekStartsOn + 7) % 7;
	const start = addDays(first, -lead);
	return Array.from({ length: mode === 'week' ? 7 : 42 }, (_, index) => addDays(start, index));
}

// The next or previous day, week or month from a day.
export function shiftAnchor(anchor: string, mode: CalendarMode, step: number): string {
	if (mode === 'day') return addDays(anchor, step);
	if (mode === 'week') return addDays(anchor, step * 7);
	const date = dayDate(anchor);
	date.setUTCDate(1);
	date.setUTCMonth(date.getUTCMonth() + step);
	return date.toISOString().slice(0, 10);
}

function renditionStatus(
	publication: { status?: string; failure_dismissed_at?: string },
	rendition: CalendarRendition
): CalendarStatus | null {
	// A draft with a date sits on the calendar until it is scheduled.
	if (publication.status === 'draft') return 'draft';
	switch (rendition.status) {
		case 'scheduled':
		case 'publishing':
			return 'queued';
		case 'published':
			return 'published';
		case 'failed':
			// A dismissed failure leaves the calendar; the post's other channels stay.
			return publication.failure_dismissed_at ? null : 'failed';
		default:
			return null;
	}
}

// Each channel's posts and free slots by day. Sent posts sit at the time they
// went out, queued ones at their channel's planned time.
export function calendarEntries<
	R extends CalendarRendition,
	P extends CalendarPublication<R>
>(input: {
	publications: readonly P[];
	slots: readonly FreeSlot[];
	timeZone: string;
	/** The channels shown; null shows every channel. */
	channels?: ChannelSelection;
	status?: CalendarFilter;
	/** Further filters on the post, such as tags and search. */
	matches?: (publication: P, rendition: R) => boolean;
}): Map<string, CalendarEntry<P, R>[]> {
	const byDay = new Map<string, CalendarEntry<P, R>[]>();
	const add = (entry: CalendarEntry<P, R>) => {
		const day = dayInZone(entry.at, input.timeZone);
		const list = byDay.get(day);
		if (list) list.push(entry);
		else byDay.set(day, [entry]);
	};
	for (const publication of input.publications) {
		for (const rendition of publication.renditions ?? []) {
			const status = renditionStatus(publication, rendition);
			if (!status) continue;
			if (input.status && input.status !== 'all' && input.status !== status) continue;
			if (!inChannels(input.channels, rendition.social_account_id)) continue;
			if (input.matches && !input.matches(publication, rendition)) continue;
			const at =
				status === 'queued' || status === 'draft'
					? renditionTime(publication, rendition)
					: renditionSentTime(publication, rendition);
			if (!at) continue;
			add({
				kind: 'post',
				key: `${publication.id}:${rendition.id}`,
				at,
				status,
				publication,
				rendition
			});
		}
	}
	for (const slot of input.slots) {
		if (!inChannels(input.channels, slot.social_account_id)) continue;
		add({
			kind: 'slot',
			key: `slot:${slot.social_account_id}:${slot.at}`,
			at: slot.at,
			accountId: slot.social_account_id
		});
	}
	for (const list of byDay.values()) {
		list.sort((left, right) => Date.parse(left.at) - Date.parse(right.at));
	}
	return byDay;
}

// One entry per post: a post's channels that share a minute and a state
// become one entry, in the order the post lists them. A channel with its own
// time, or one that failed while the others went out, stays its own entry.
export function calendarGroups<P extends { id: string }, R>(
	posts: readonly CalendarPost<P, R>[]
): CalendarGroup<P, R>[] {
	const groups = new Map<string, CalendarGroup<P, R>>();
	for (const post of posts) {
		const minute = Math.floor(Date.parse(post.at) / 60_000);
		const key = `${post.publication.id}:${minute}:${post.status}`;
		const group = groups.get(key);
		if (group) group.renditions.push(post.rendition);
		else groups.set(key, { ...post, key, renditions: [post.rendition] });
	}
	return [...groups.values()];
}

// The weeks a month view shows: a last week wholly in the next month is left out.
export function monthWeeks(days: readonly string[], anchor: string): string[] {
	const month = anchor.slice(0, 7);
	const weeks = [...days];
	while (weeks.length > 28 && weeks.slice(-7).every((day) => day.slice(0, 7) !== month)) {
		weeks.splice(-7);
	}
	return weeks;
}

// Posts under the hour they fall in, hours in order.
export function byHour<T extends { at: string }>(
	items: readonly T[],
	timeZone: string
): { hour: number; items: T[] }[] {
	const hours = new Map<number, T[]>();
	for (const item of items) {
		const hour = hourInZone(item.at, timeZone);
		const list = hours.get(hour);
		if (list) list.push(item);
		else hours.set(hour, [item]);
	}
	return [...hours.entries()]
		.toSorted((left, right) => left[0] - right[0])
		.map(([hour, list]) => ({ hour, items: list }));
}

type TitledRendition = { title?: string; segments?: { title?: string }[] | null };

// The headline a calendar card shows: the destination's own title (a YouTube
// video's), else nothing, and the caller falls back to the post text.
export function renditionTitle(rendition: TitledRendition): string {
	return (
		rendition.title?.trim() ||
		rendition.segments?.find((segment) => segment.title?.trim())?.title?.trim() ||
		''
	);
}

// The words an entry stands for: one channel's own title or text, or what
// several channels share.
export function calendarGroupText(item: CalendarGroup): string {
	const single = item.renditions.length === 1 ? item.renditions[0] : undefined;
	return (single && renditionTitle(single)) || postText(item.publication, single);
}

// True once every channel of a sent entry has lost it on its network (#108).
export function calendarGroupGone(item: CalendarGroup): boolean {
	return item.status === 'published' && item.renditions.every((rendition) => offNetwork(rendition));
}

// A drop on an hour cell lands on a quarter hour, from where in the cell it falls.
export function quarterFromOffset(offset: number, height: number): number {
	if (height <= 0) return 0;
	return Math.min(3, Math.max(0, Math.floor((offset / height) * 4)));
}
