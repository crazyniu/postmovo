// PostMovo fork: Buffer's Community groups comments by the post they are on,
// and nests replies under the comment they answer.
import type { components } from '#lib/api/types.js';

export type EngagementItem = components['schemas']['EngagementItem'];
export type CommunityView = 'post' | 'list';

type Item = Pick<
	EngagementItem,
	| 'id'
	| 'publication_id'
	| 'rendition_id'
	| 'social_account_id'
	| 'platform'
	| 'publication_title'
	| 'publication_excerpt'
	| 'provider_post_url'
	| 'remote_id'
	| 'parent_remote_id'
	| 'is_ours'
	| 'read_at'
	| 'created_at'
	| 'remote_created_at'
>;

export type PostGroup<T extends Item> = {
	key: string;
	publicationId: string;
	accountId: string;
	platform: string;
	title: string;
	url: string;
	latestAt: string;
	unanswered: number;
	threads: Thread<T>[];
};
export type Thread<T extends Item> = { comment: T; replies: T[] };

export function communityViewFromURL(url: { searchParams: Pick<URLSearchParams, 'get'> }) {
	return url.searchParams.get('view') === 'list' ? 'list' : 'post';
}

export function itemTime(item: Pick<Item, 'remote_created_at' | 'created_at'>): string {
	return item.remote_created_at || item.created_at;
}

// A comment someone else wrote that nobody has answered or marked answered.
export function isUnanswered(item: Pick<Item, 'is_ours' | 'read_at'>): boolean {
	return !item.is_ours && !item.read_at;
}

// Comments under each post, newest post first, oldest comment first in a post.
// A reply sits under the comment it answers when that comment is loaded.
export function groupByPost<T extends Item>(items: readonly T[]): PostGroup<T>[] {
	const groups = new Map<string, { group: PostGroup<T>; items: T[] }>();
	for (const item of items) {
		const key = item.rendition_id || item.publication_id || `item:${item.id}`;
		let entry = groups.get(key);
		if (!entry) {
			entry = {
				group: {
					key,
					publicationId: item.publication_id ?? '',
					accountId: item.social_account_id,
					platform: item.platform,
					title: item.publication_title?.trim() || item.publication_excerpt?.trim() || '',
					url: item.provider_post_url ?? '',
					latestAt: itemTime(item),
					unanswered: 0,
					threads: []
				},
				items: []
			};
			groups.set(key, entry);
		}
		entry.items.push(item);
		if (isUnanswered(item)) entry.group.unanswered += 1;
		if (Date.parse(itemTime(item)) > Date.parse(entry.group.latestAt)) {
			entry.group.latestAt = itemTime(item);
		}
	}
	const result: PostGroup<T>[] = [];
	for (const { group, items: postItems } of groups.values()) {
		group.threads = threads(postItems);
		result.push(group);
	}
	return result.sort((left, right) => Date.parse(right.latestAt) - Date.parse(left.latestAt));
}

function threads<T extends Item>(items: readonly T[]): Thread<T>[] {
	const byTime = [...items].sort(
		(left, right) => Date.parse(itemTime(left)) - Date.parse(itemTime(right))
	);
	const remoteIds = new Set(byTime.map((item) => item.remote_id).filter(Boolean));
	const list: Thread<T>[] = [];
	const byRemote = new Map<string, Thread<T>>();
	for (const item of byTime) {
		const parent = item.parent_remote_id;
		if (parent && remoteIds.has(parent)) continue;
		const thread = { comment: item, replies: [] };
		list.push(thread);
		if (item.remote_id) byRemote.set(item.remote_id, thread);
	}
	for (const item of byTime) {
		const parent = item.parent_remote_id;
		if (!parent || !remoteIds.has(parent)) continue;
		// Replies to a reply join the top comment's thread.
		let root = byRemote.get(parent);
		if (!root) {
			const parentItem = byTime.find((candidate) => candidate.remote_id === parent);
			root = parentItem?.parent_remote_id ? byRemote.get(parentItem.parent_remote_id) : undefined;
		}
		root?.replies.push(item);
	}
	return list;
}

type SyncState = Pick<
	components['schemas']['EngagementSyncState'],
	'social_account_id' | 'platform' | 'status' | 'error_code' | 'feed'
>;
export type ChannelProblem = { accountId: string; platform: string; problem: 'reconnect' | 'off' };

// Channels whose comments can't be read: comments turned off, or the channel
// needs reconnecting. Other collection trouble retries by itself.
export function channelProblems(states: readonly SyncState[]): ChannelProblem[] {
	const problems = new Map<string, ChannelProblem>();
	for (const state of states) {
		if (state.feed && state.feed !== 'comments') continue;
		const code = state.error_code.toLowerCase();
		const problem =
			state.status === 'disabled' || code === 'feature_disabled'
				? 'off'
				: state.status === 'permission_required' ||
					  code.includes('permission') ||
					  code.includes('auth')
					? 'reconnect'
					: null;
		if (!problem) continue;
		const known = problems.get(state.social_account_id);
		// Reconnecting is the bigger problem: turning comments on wouldn't help yet.
		if (known?.problem === 'reconnect') continue;
		problems.set(state.social_account_id, {
			accountId: state.social_account_id,
			platform: state.platform,
			problem
		});
	}
	return [...problems.values()];
}

export type PostSort = 'recent' | 'unanswered';

// Posts in the strip: latest activity first, or most unanswered first.
export function sortGroups<T extends Item>(groups: readonly PostGroup<T>[], sort: PostSort) {
	const recent = (left: PostGroup<T>, right: PostGroup<T>) =>
		Date.parse(right.latestAt) - Date.parse(left.latestAt);
	return [...groups].sort((left, right) =>
		sort === 'unanswered'
			? right.unanswered - left.unanswered || recent(left, right)
			: recent(left, right)
	);
}

// Where a comment lives on its network: YouTube and Facebook can open the
// comment itself; elsewhere the post it is on.
export function commentUrl(
	item: Pick<Item, 'platform' | 'provider_post_url' | 'remote_id'>
): string {
	const post = item.provider_post_url ?? '';
	if (!post || !item.remote_id) return post;
	let url: URL;
	try {
		url = new URL(post);
	} catch {
		return post;
	}
	if (item.platform === 'youtube') {
		const video =
			url.searchParams.get('v') ||
			(url.hostname === 'youtu.be' ? url.pathname.slice(1) : '') ||
			url.pathname.match(/^\/shorts\/([^/]+)/)?.[1] ||
			'';
		if (!video) return post;
		return `https://www.youtube.com/watch?v=${encodeURIComponent(video)}&lc=${encodeURIComponent(item.remote_id)}`;
	}
	if (item.platform === 'facebook') {
		// Graph comment ids are {post}_{comment}; the link takes the comment part.
		url.searchParams.set('comment_id', item.remote_id.split('_').at(-1) ?? item.remote_id);
		return url.toString();
	}
	return post;
}
