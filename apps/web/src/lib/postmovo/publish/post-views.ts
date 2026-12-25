// The Posts page's grid and table: one row or card per post, their order, and
// the dates and states they show.
import { addDays, calendarDays } from './calendar.ts';
import { dayInZone, renditionTime } from './queue.ts';
import type { ChannelSelection } from './channel-filter.ts';

export type PostLayout = 'grid' | 'table';
export const postSorts = ['newest', 'oldest', 'created', 'created-oldest'] as const;
export type PostSort = (typeof postSorts)[number];
export const postDatePresets = ['today', 'tomorrow', 'week', 'next-week', 'month'] as const;
export type PostDatePreset = (typeof postDatePresets)[number];
/** A range by name, or two days: `2026-12-01..2026-12-24`, open where one is left out. */
export type PostDateRange = PostDatePreset | `${string}..${string}`;

// One channel a post goes to, as the grid and table draw it.
export type PostChannel = {
	id: string;
	name: string;
	platform: string;
	avatarUrl?: string;
	/** The post there; empty while it is not out. */
	url: string;
	/** How it stands there, and what went wrong. */
	status: string;
	problem: string;
};

// One post as the grid and the table list it.
export type PostRow<P> = {
	publication: P;
	channels: PostChannel[];
	/** The state chip's words and colour. */
	status: string;
	tone: 'secondary' | 'info' | 'success' | 'warning' | 'destructive';
	/** The moment the post is listed under. */
	at: string;
	/** Why a destination failed, in the provider's words. */
	error: string;
	/** What stands in the post's way, such as a channel to reconnect. */
	warning: string;
};

export type PostTone = PostRow<unknown>['tone'];

// The chip colour for a post's or a destination's state.
export function postTone(status: string): PostTone {
	switch (status) {
		case 'published':
			return 'success';
		case 'failed':
			return 'destructive';
		case 'partly':
			return 'warning';
		case 'retrying':
		case 'scheduled':
		case 'publishing':
		case 'ready':
			return 'info';
		default:
			return 'secondary';
	}
}

type Params = { searchParams: Pick<URLSearchParams, 'get'> };

// The view the URL names, else the one last used in this workspace, else
// the grid.
export function postLayout(url: Params, remembered: string | null): PostLayout {
	const named = url.searchParams.get('view');
	if (named === 'grid' || named === 'table') return named;
	return remembered === 'table' ? 'table' : 'grid';
}

/** The order the address names, else the one last used in this workspace. */
export function postSort(url: Params, remembered: string | null = null): PostSort {
	const known = (name: string | null) => postSorts.find((sort) => sort === name);
	return known(url.searchParams.get('sort')) ?? known(remembered) ?? 'newest';
}
/** An order that starts at the far end needs every post before its first is known. */
export function oldestFirst(sort: PostSort): boolean {
	return sort === 'oldest' || sort === 'created-oldest';
}

export function postDateRange(url: Params): PostDateRange | '' {
	// `date` is the calendar's day, so the range has its own parameter.
	const named = url.searchParams.get('when') ?? '';
	const { from, to } = ownDates(named);
	if (from || to) return `${from}..${to}`;
	return postDatePresets.find((preset) => preset === named) ?? '';
}

interface OwnDates {
	from: string;
	to: string;
}
/** The first and last day of a range with days of its own; empty where it is open. */
export function ownDates(range: string): OwnDates {
	const [, from = '', to = ''] = /^(\d{4}-\d{2}-\d{2})?\.\.(\d{4}-\d{2}-\d{2})?$/.exec(range) ?? [];
	return { from, to };
}

type DatedPost = {
	status?: string;
	scheduled_at?: string;
	actual_run_at?: string;
	updated_at?: string;
	failure_dismissed_at?: string;
	renditions?:
		| readonly {
				status?: string;
				schedule_override?: string;
				published_at?: string;
				delivery?: { state?: string };
		  }[]
		| null;
};

type HandedOver = { status?: string; delivery?: { state?: string } };

// The network has the post and its owner finishes it in the network's own app.
export function awaitsUser(post: { renditions?: readonly HandedOver[] | null }): boolean {
	return Boolean(post.renditions?.some(handedOver));
}
export function handedOver(rendition: HandedOver): boolean {
	return rendition.status === 'publishing' && rendition.delivery?.state === 'awaiting_user';
}

// The person posts this destination themselves; PostMovo only reminds them.
export function postedByPerson(rendition: { status?: string; delivery_mode?: string }): boolean {
	return rendition.delivery_mode === 'reminder' && rendition.status === 'scheduled';
}

// A YouTube video that an app planned: a person approves it before it goes out.
export function awaitsVideoApproval(rendition: { awaiting_approval?: boolean }): boolean {
	return rendition.awaiting_approval === true;
}

// Whether a waiting destination should be out by now. Sharing a post now keeps
// its planned time and sets the moment it was to go out.
export function timeHasCome(
	publication: { scheduled_at?: string; actual_run_at?: string },
	rendition: { schedule_override?: string },
	now: number
): boolean {
	const own = rendition.schedule_override;
	const times = (own ? [own] : [publication.scheduled_at, publication.actual_run_at]).flatMap(
		(at) => (at ? [Date.parse(at)] : [])
	);
	return times.length === 0 || Math.min(...times) <= now;
}

// The moment a post is listed under: when it went out, when its first
// destination goes out, or when a draft was last changed.
export function postDate(publication: DatedPost): string {
	if (publication.status === 'published' || publication.status === 'failed') {
		return publication.actual_run_at || publication.scheduled_at || publication.updated_at || '';
	}
	if (publication.status === 'draft') {
		return publication.scheduled_at || publication.updated_at || '';
	}
	// Checking on a post that waits in TikTok's inbox updates it every few minutes.
	if (awaitsUser(publication)) {
		return publication.scheduled_at || publication.actual_run_at || publication.updated_at || '';
	}
	const times = (publication.renditions ?? [])
		.map((rendition) => renditionTime(publication, rendition))
		.filter(Boolean)
		.sort();
	return times[0] || publication.scheduled_at || publication.updated_at || '';
}

/** The moment a post is sorted by: when it goes or went out, or when it was made. */
export function sortDate(post: DatedPost & { created_at?: string }, sort: PostSort): string {
	return sort === 'created' || sort === 'created-oldest' ? (post.created_at ?? '') : postDate(post);
}

export function sortPosts<P extends DatedPost & { created_at?: string }>(
	posts: readonly P[],
	sort: PostSort
): P[] {
	const direction = oldestFirst(sort) ? 1 : -1;
	return posts
		.map((post, index) => ({ post, index, at: sortDate(post, sort) }))
		.sort((a, b) => (a.at < b.at ? -direction : a.at > b.at ? direction : a.index - b.index))
		.map((entry) => entry.post);
}

// Whether an instant falls in a range of the viewer's zone. Weeks start on
// `weekStartsOn` (0 is Sunday).
export function inDateRange(
	at: string,
	range: PostDateRange | '',
	now: Date,
	timeZone: string,
	weekStartsOn: number
): boolean {
	if (!range) return true;
	if (!at) return false;
	const day = dayInZone(at, timeZone);
	const today = dayInZone(now, timeZone);
	switch (range) {
		case 'today':
			return day === today;
		case 'tomorrow':
			return day === addDays(today, 1);
		case 'month':
			return day.slice(0, 7) === today.slice(0, 7);
		case 'week':
		case 'next-week': {
			const [first] = calendarDays(today, 'week', weekStartsOn);
			const start = addDays(first, range === 'week' ? 0 : 7);
			return day >= start && day < addDays(start, 7);
		}
		default: {
			const { from, to } = ownDates(range);
			return day >= from && (!to || day <= to);
		}
	}
}

// The channels a choice of platforms leaves: the chosen channels that are on
// one of them. Null still means every channel.
export function platformChannels(
	accounts: readonly { id: string; platform: string }[],
	platforms: readonly string[],
	channels: ChannelSelection
): ChannelSelection {
	if (!platforms.length) return channels;
	return accounts
		.filter((account) => platforms.includes(account.platform))
		.map((account) => account.id)
		.filter((id) => !channels || channels.includes(id));
}

// The platforms the workspace has channels on, each once, in channel order.
export function platformsOf(accounts: readonly { platform: string }[]): string[] {
	return [...new Set(accounts.map((account) => account.platform).filter(Boolean))];
}
