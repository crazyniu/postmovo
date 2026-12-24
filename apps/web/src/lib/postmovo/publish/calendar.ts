// The Posts calendar: a month or a week in the time zone it shows, with one
// entry for each post and moment and the networks it goes to then.
import { triesAgain } from '#lib/delivery-outcome.ts';
import { offNetwork } from './network-deletion.ts';
import {
	dayInZone,
	renditionSentTime,
	renditionTime,
	timeInZone,
	type Publication,
	type Rendition
} from './queue.ts';
import { excerptText, renditionTitle } from './post-title.ts';

export type CalendarMode = 'week' | 'month';
export type CalendarStatus = 'queued' | 'draft' | 'published' | 'failed';
type CalendarRendition = Pick<
	Rendition,
	'id' | 'status' | 'social_account_id' | 'schedule_override' | 'published_at'
> &
	Partial<Pick<Rendition, 'error_retryable'>>;
type CalendarPublication<R extends CalendarRendition> = {
	id: string;
	status?: string;
	scheduled_at?: string;
	actual_run_at?: string;
	failure_dismissed_at?: string;
	renditions?: R[] | null;
};
export type CalendarPost<P = Publication, R = Rendition> = {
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

const dayMs = 86_400_000;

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

/** The minutes from midnight to an instant, in a time zone. */
export function minutesInZone(at: string, timeZone: string): number {
	const [hour, minute] = timeInZone(at, timeZone).split(':').map(Number);
	return hour * 60 + minute;
}

// The days a view shows around a day: its week from the week start (0 Sunday …
// 6 Saturday), or six whole weeks around its month.
export function calendarDays(anchor: string, mode: CalendarMode, weekStartsOn: number): string[] {
	const first = mode === 'week' ? anchor : `${anchor.slice(0, 8)}01`;
	const lead = (dayDate(first).getUTCDay() - weekStartsOn + 7) % 7;
	const start = addDays(first, -lead);
	return Array.from({ length: mode === 'week' ? 7 : 42 }, (_, index) => addDays(start, index));
}

// The next or previous week or month from a day.
export function shiftAnchor(anchor: string, mode: CalendarMode, step: number): string {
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
			if (triesAgain(rendition)) return 'queued';
			// A dismissed failure leaves the calendar; the post's other channels stay.
			return publication.failure_dismissed_at ? null : 'failed';
		default:
			return null;
	}
}

// Each channel's posts by day. Sent posts sit at the time they went out,
// queued ones at their channel's planned time.
export function calendarEntries<
	R extends CalendarRendition,
	P extends CalendarPublication<R>
>(input: {
	publications: readonly P[];
	timeZone: string;
	/** What the page's filters leave. */
	matches?: (publication: P, rendition: R) => boolean;
}): Map<string, CalendarPost<P, R>[]> {
	const byDay = new Map<string, CalendarPost<P, R>[]>();
	for (const publication of input.publications) {
		for (const rendition of publication.renditions ?? []) {
			const status = renditionStatus(publication, rendition);
			if (!status || (input.matches && !input.matches(publication, rendition))) continue;
			const at =
				status === 'queued' || status === 'draft'
					? renditionTime(publication, rendition)
					: renditionSentTime(publication, rendition);
			if (!at) continue;
			const day = dayInZone(at, input.timeZone);
			const entry = {
				key: `${publication.id}:${rendition.id}`,
				at,
				status,
				publication,
				rendition
			};
			const list = byDay.get(day);
			if (list) list.push(entry);
			else byDay.set(day, [entry]);
		}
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

// The words an entry stands for: one channel's own title or text, or what
// several channels share.
export function calendarGroupText(item: CalendarGroup): string {
	const single = item.renditions.length === 1 ? item.renditions[0] : undefined;
	return (single && renditionTitle(single)) || excerptText(item.publication, single);
}

// True once every channel of a sent entry has lost it on its network (#108).
export function calendarGroupGone(item: CalendarGroup): boolean {
	return item.status === 'published' && item.renditions.every((rendition) => offNetwork(rendition));
}

const dayMinutes = 24 * 60;

/** The minute of the day, on a step such as a quarter hour, at a height in a day's column. */
export function minutesFromOffset(offset: number, height: number, step: number): number {
	if (height <= 0) return 0;
	const minutes = Math.floor(((offset / height) * dayMinutes) / step) * step;
	return Math.min(dayMinutes - step, Math.max(0, minutes));
}

export interface PlacedEntry<T> {
	item: T;
	/** Minutes from midnight. */
	start: number;
	/** How long the card stands: less than a whole card where the next one follows. */
	length: number;
	column: number;
	columns: number;
}

/**
 * Where a day's entries stand in its column of the week: those that would
 * cover one another stand side by side, at most `most` of them, and a card is
 * cut short where the next one in its place begins.
 */
export function placeEntries<T>(
	entries: readonly { item: T; start: number }[],
	card: number,
	most: number
): PlacedEntry<T>[] {
	const placed: PlacedEntry<T>[] = [];
	// The entries that touch one another share the day's width.
	let run: PlacedEntry<T>[] = [];
	let last: (PlacedEntry<T> | undefined)[] = [];
	const close = () => {
		for (const entry of run) entry.columns = last.length;
		placed.push(...run);
		run = [];
		last = [];
	};
	for (const { item, start: wanted } of entries.toSorted((a, b) => a.start - b.start)) {
		// A card at the end of the day stands whole above midnight.
		const start = Math.min(wanted, dayMinutes - card);
		const ends = last.map((entry) => (entry ? entry.start + card : 0));
		if (run.length && ends.every((end) => end <= start)) close();
		const free = last.findIndex((_, index) => ends[index] <= start);
		const column =
			free >= 0 ? free : last.length < most ? last.length : ends.indexOf(Math.min(...ends));
		const before = last[column];
		if (before) before.length = Math.min(card, Math.max(0, start - before.start));
		const entry = { item, start, length: card, column, columns: 1 };
		last[column] = entry;
		run.push(entry);
	}
	close();
	return placed.filter((entry) => entry.length > 0);
}
