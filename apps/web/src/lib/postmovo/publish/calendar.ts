// The Posts calendar: a month or a week in the time zone it shows, with one
// entry for each post and the networks that share its planned time.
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
type CalendarRendition = Pick<
	Rendition,
	'id' | 'status' | 'social_account_id' | 'schedule_override' | 'published_at'
> &
	Partial<Pick<Rendition, 'error_retryable' | 'error_message' | 'delivery'>>;
type CalendarPublication<R extends CalendarRendition> = {
	id: string;
	status?: string;
	scheduled_at?: string;
	actual_run_at?: string;
	failure_dismissed_at?: string;
	renditions?: R[] | null;
};
/** A post on the calendar, with the networks that share its planned time. */
export type CalendarGroup<P = Publication, R = Rendition> = {
	key: string;
	at: string;
	/** A draft with a day, a post that waits for its time, or one that went out or was tried. */
	stage: 'draft' | 'planned' | 'out';
	publication: P;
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

function stageOf<R extends CalendarRendition>(
	publication: CalendarPublication<R>,
	rendition: R
): CalendarGroup['stage'] | null {
	// A draft with a date sits on the calendar until it is scheduled.
	if (publication.status === 'draft') return 'draft';
	switch (rendition.status) {
		case 'scheduled': {
			// One that is tried again stays with the networks it was planned with.
			const tried = publication.status === 'publishing' || rendition.delivery;
			return tried || rendition.error_message ? 'out' : 'planned';
		}
		case 'publishing':
		case 'published':
			return 'out';
		case 'failed':
			// A dismissed failure leaves the calendar; the post's other networks stay.
			return publication.failure_dismissed_at && !triesAgain(rendition) ? null : 'out';
		default:
			return null;
	}
}

/** An entry stands where the first of its networks went out, else at the time they share. */
function entryTime<R extends CalendarRendition>(
	publication: CalendarPublication<R>,
	renditions: readonly R[],
	stage: CalendarGroup['stage']
): string {
	const [first] = renditions
		.flatMap((rendition) => rendition.published_at || [])
		.sort((left, right) => Date.parse(left) - Date.parse(right));
	if (first) return first;
	return stage === 'out'
		? renditionSentTime(publication, renditions[0])
		: renditionTime(publication, renditions[0]);
}

/**
 * The posts by day. A post is one entry for all networks that share its
 * planned time, also for one that failed or was tried again later. Networks
 * with a time of their own, and those that still wait after others went out,
 * are a second entry.
 */
export function calendarEntries<
	R extends CalendarRendition,
	P extends CalendarPublication<R>
>(input: {
	publications: readonly P[];
	timeZone: string;
	/** What the page's filters leave. */
	matches?: (publication: P, rendition: R) => boolean;
}): Map<string, CalendarGroup<P, R>[]> {
	const entries: CalendarGroup<P, R>[] = [];
	for (const publication of input.publications) {
		const parts = new Map<string, { stage: CalendarGroup['stage']; renditions: R[] }>();
		for (const rendition of publication.renditions ?? []) {
			const stage = stageOf(publication, rendition);
			if (!stage || (input.matches && !input.matches(publication, rendition))) continue;
			const key = `${publication.id}:${rendition.schedule_override ?? ''}:${stage}`;
			const part = parts.get(key);
			if (part) part.renditions.push(rendition);
			else parts.set(key, { stage, renditions: [rendition] });
		}
		for (const [key, { stage, renditions }] of parts) {
			const at = entryTime(publication, renditions, stage);
			if (at) entries.push({ key, at, stage, publication, renditions });
		}
	}
	const byDay = new Map<string, CalendarGroup<P, R>[]>();
	for (const entry of entries.sort((a, b) => Date.parse(a.at) - Date.parse(b.at))) {
		const day = dayInZone(entry.at, input.timeZone);
		const list = byDay.get(day);
		if (list) list.push(entry);
		else byDay.set(day, [entry]);
	}
	return byDay;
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
	return item.stage === 'out' && item.renditions.every((rendition) => offNetwork(rendition));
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
	/** How many entries found no room beside this one. */
	more: number;
}

/**
 * Where a day's entries stand in its column of the week: those that would
 * cover one another stand side by side, at most `most` of them, and a card is
 * cut short where the next one in its place begins. An entry that would leave
 * the one before it less than `least` minutes is only counted.
 */
export function placeEntries<T>(
	entries: readonly { item: T; start: number }[],
	card: number,
	most: number,
	least: number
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
		if (before && start - before.start < least) {
			before.more += 1;
			continue;
		}
		const entry = { item, start, length: card, column, columns: 1, more: 0 };
		if (before && before.start + card > start) {
			// The number moves on to the card that stands whole.
			before.length = start - before.start;
			entry.more = before.more;
			before.more = 0;
		}
		last[column] = entry;
		run.push(entry);
	}
	close();
	return placed;
}
