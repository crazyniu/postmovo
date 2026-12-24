// PostMovo fork: the Posts page's grid and table views and their toolbar,
// laid out as Zernio's posts page: one row or card per post, a platform
// select, a sort select and a filter menu over the Publish tabs.
import { dayInZone, renditionTime, type PublishTab } from './queue.ts';
import type { ChannelSelection } from './channel-filter.ts';
import type { PostNumbers } from './post-numbers.ts';

export type PostLayout = 'grid' | 'table';
export type PostSort = 'newest' | 'oldest';
export type PostDateRange = 'today' | 'week' | 'month';

// One channel a post goes to, as the grid and table draw it.
export type PostChannel = { id: string; name: string; platform: string; avatarUrl?: string };

// One post as the grid and the table list it.
export type PostRow<P> = {
	publication: P;
	channels: PostChannel[];
	/** The state chip's words and colour. */
	status: string;
	tone: 'neutral' | 'info' | 'success' | 'warning' | 'destructive';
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
		case 'retrying':
		case 'scheduled':
		case 'publishing':
		case 'ready':
			return 'info';
		default:
			return 'neutral';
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

// The queue reads soonest first; drafts and sent posts read newest first.
export function postSort(url: Params, tab: PublishTab): PostSort {
	const named = url.searchParams.get('sort');
	if (named === 'newest' || named === 'oldest') return named;
	return tab === 'queue' ? 'oldest' : 'newest';
}

export function postDateRange(url: Params): PostDateRange | '' {
	// `date` is the calendar's day, so the range has its own parameter.
	const named = url.searchParams.get('when');
	return named === 'today' || named === 'week' || named === 'month' ? named : '';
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

// Each channel of a post goes out at its own time, so one that was sent is
// listed under Sent while the others still wait in the queue. A tab lists only
// the channels that belong to it, and leaves out a failure someone dismissed.
export function tabDestinations<R extends { status?: string }>(
	publication: { failure_dismissed_at?: string; renditions?: readonly R[] | null },
	tab: PublishTab
): R[] {
	const destinations = publication.renditions ?? [];
	if (tab === 'queue') return destinations.filter(stillWaits);
	if (tab === 'sent')
		return destinations.filter((destination) =>
			destination.status === 'failed'
				? !publication.failure_dismissed_at
				: destination.status === 'published'
		);
	return [...destinations];
}
function stillWaits(destination: { status?: string }): boolean {
	return destination.status !== 'published' && destination.status !== 'failed';
}

// The moment a tab lists a post under: in the queue when its next channel goes
// out, under Sent when its last one so far did. `shown` keeps the channels the
// page is narrowed to, so a channel's own page dates a post by that channel.
export function tabDate<P extends DatedPost>(
	publication: P,
	tab: PublishTab,
	shown: (destination: NonNullable<P['renditions']>[number]) => boolean = () => true
): string {
	const destinations = publication.renditions ?? [];
	const own = tabDestinations(publication, tab).filter(shown);
	if (own.length === 0 || own.length === destinations.length) return postDate(publication);
	if (tab === 'queue') {
		const times = own.map((destination) => renditionTime(publication, destination)).filter(Boolean);
		return times.sort()[0] || postDate(publication);
	}
	const sent = own.map((destination) => destination.published_at ?? '').filter(Boolean);
	return sent.sort().at(-1) || postDate(publication);
}

export function sortPosts<P extends DatedPost>(
	posts: readonly P[],
	sort: PostSort,
	dateOf: (post: P) => string = postDate
): P[] {
	const direction = sort === 'oldest' ? 1 : -1;
	return posts
		.map((post, index) => ({ post, index, at: dateOf(post) }))
		.sort((a, b) => (a.at < b.at ? -direction : a.at > b.at ? direction : a.index - b.index))
		.map((entry) => entry.post);
}

// Whether an instant falls in today, this week or this month of the viewer's
// zone. Weeks start on `weekStartsOn` (0 is Sunday).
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
	if (range === 'today') return day === today;
	if (range === 'month') return day.slice(0, 7) === today.slice(0, 7);
	// Noon UTC of a calendar day keeps date arithmetic clear of zone shifts.
	const noon = (value: string) => new Date(`${value}T12:00:00Z`);
	const offset = (noon(today).getUTCDay() - weekStartsOn + 7) % 7;
	const start = noon(today).getTime() - offset * 86_400_000;
	const moment = noon(day).getTime();
	return moment >= start && moment < start + 7 * 86_400_000;
}

// The channels a platform choice leaves: the chosen channels that are on
// that platform. Null still means every channel.
export function platformChannels(
	accounts: readonly { id: string; platform: string }[],
	platform: string,
	channels: ChannelSelection
): ChannelSelection {
	if (!platform) return channels;
	return accounts
		.filter((account) => account.platform === platform)
		.map((account) => account.id)
		.filter((id) => !channels || channels.includes(id));
}

// The platforms the workspace has channels on, each once, in channel order.
export function platformsOf(accounts: readonly { platform: string }[]): string[] {
	return [...new Set(accounts.map((account) => account.platform).filter(Boolean))];
}

const summed = [
	'likes',
	'comments',
	'shares',
	'saves',
	'clicks',
	'views',
	'impressions',
	'reach',
	'engagement'
] as const;

// A post's numbers across its destinations. A number stays undefined until
// one destination reports it, so the table can show a dash instead of zero.
export function sumNumbers(
	renditionIds: readonly string[],
	byRendition: ReadonlyMap<string, PostNumbers>
): PostNumbers {
	const total: PostNumbers = {};
	for (const id of renditionIds) {
		const numbers = byRendition.get(id);
		if (!numbers) continue;
		for (const key of summed) {
			const value = numbers[key];
			if (value !== undefined) total[key] = (total[key] ?? 0) + value;
		}
	}
	return total;
}

// The start of a post's id, as the copy chip shows it.
export function shortId(id: string): string {
	return id.length > 8 ? `${id.slice(0, 7)}…` : id;
}
