// PostMovo fork: saved views, as Buffer's bookmark. A view is the page a
// person was on with its filters, kept as a local path with a query.
import type { ReadonlyURL } from '$app/state';
import { m } from '#lib/paraglide/messages.js';

/** The pages a view can point at, with the name a new view starts from. */
const viewPages: readonly { path: string; name: () => string }[] = [
	{ path: '/publications', name: m.common_posts },
	{ path: '/calendar', name: m.common_posts },
	{ path: '/create', name: m.common_ideas },
	{ path: '/create/templates', name: m.common_templates },
	{ path: '/create/feeds', name: m.postmovo_nav_feeds },
	{ path: '/community', name: m.common_inbox },
	{ path: '/community/mentions', name: m.common_mentions },
	{ path: '/insights', name: m.common_analytics },
	{ path: '/insights/inbox', name: m.common_analytics }
];

// The workspace is the view's own, and one-shot parameters are not filters.
const transient = new Set(['workspace_id', 'goal', 'post', 'publication', 'open']);

function filters(search: string): [string, string][] {
	return [...new URLSearchParams(search)]
		.filter(([key, value]) => !transient.has(key) && value !== '')
		.sort(([a, x], [b, y]) => a.localeCompare(b) || x.localeCompare(y));
}

/** The path to save for the page being looked at, or null where views do not apply. */
export function viewPath(url: Pick<ReadonlyURL, 'pathname' | 'search'>): string | null {
	if (!viewPages.some((page) => page.path === url.pathname)) return null;
	const query = new URLSearchParams(filters(url.search)).toString();
	return query ? `${url.pathname}?${query}` : url.pathname;
}

/** Whether a saved path is the page and filters being looked at. */
export function sameView(saved: string, url: Pick<ReadonlyURL, 'pathname' | 'search'>): boolean {
	const [path, search = ''] = saved.split('?');
	if (path !== url.pathname) return false;
	const mine = filters(url.search);
	const theirs = filters(search);
	return (
		mine.length === theirs.length &&
		mine.every(([key, value], index) => theirs[index][0] === key && theirs[index][1] === value)
	);
}

/** A starting name for a new view: the page, and the channel when one is chosen. */
export function suggestedViewName(pathname: string, channelName: string): string {
	const page = viewPages.find((entry) => entry.path === pathname)?.name() ?? '';
	return channelName ? `${channelName} · ${page}` : page;
}
