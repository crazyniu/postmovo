// The Inbox groups comments by the post they are on, and nests replies under
// the comment they answer.
import type { components } from '#lib/api/types.js';

export type EngagementItem = components['schemas']['EngagementItem'];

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

export function itemTime(item: Pick<Item, 'remote_created_at' | 'created_at'>): string {
	return item.remote_created_at || item.created_at;
}

// A comment someone else wrote that nobody has answered or marked answered.
export function isUnanswered(item: Pick<Item, 'is_ours' | 'read_at'>): boolean {
	return !item.is_ours && !item.read_at;
}

// The answer an app wrote for a comment that still waits for one. A person
// sends it, changes it or throws it away.
export function preparedReply(
	item: Pick<EngagementItem, 'is_ours' | 'read_at' | 'prepared_reply'>
): string {
	return isUnanswered(item) ? (item.prepared_reply ?? '') : '';
}

const postTitle = (item: Item) =>
	item.publication_title?.trim() || item.publication_excerpt?.trim() || '';

// A mention stands by itself, also when several are under one post.
export function mentionsAlone<T extends Item>(items: readonly T[]): PostGroup<T>[] {
	return items
		.filter((item) => !item.is_ours)
		.map((item) => ({
			key: item.id,
			publicationId: item.publication_id ?? '',
			accountId: item.social_account_id,
			platform: item.platform,
			title: postTitle(item),
			url: item.provider_post_url ?? '',
			latestAt: itemTime(item),
			unanswered: isUnanswered(item) ? 1 : 0,
			threads: [{ comment: item, replies: [] }]
		}));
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
					title: postTitle(item),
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
	const byRemote = new Map<string, T>();
	for (const item of byTime) if (item.remote_id) byRemote.set(item.remote_id, item);
	// The comment a reply, or a reply to a reply, stands under in the end.
	const topOf = (item: T): T => {
		const passed = new Set([item]);
		let top = item;
		for (;;) {
			const parent = top.parent_remote_id ? byRemote.get(top.parent_remote_id) : undefined;
			if (!parent) return top;
			// Comments that answer each other in a circle have no top.
			if (passed.has(parent)) return item;
			passed.add(parent);
			top = parent;
		}
	};
	const byTop = new Map<T, Thread<T>>();
	for (const item of byTime) {
		if (topOf(item) === item) byTop.set(item, { comment: item, replies: [] });
	}
	for (const item of byTime) {
		if (!byTop.has(item)) byTop.get(topOf(item))?.replies.push(item);
	}
	return [...byTop.values()];
}

type SyncState = Pick<
	components['schemas']['EngagementSyncState'],
	'social_account_id' | 'platform' | 'status' | 'error_code' | 'feed'
>;
export type UnreadableChannel = Pick<SyncState, 'platform'> & { accountId: string };

// Channels whose comments can't be read until they are reconnected, each once.
// Other trouble goes away by itself.
export function channelsToReconnect(states: readonly SyncState[]): UnreadableChannel[] {
	const channels = new Map<string, UnreadableChannel>();
	for (const state of states) {
		if (state.feed && state.feed !== 'comments') continue;
		const code = state.error_code.toLowerCase();
		const refused =
			state.status === 'permission_required' ||
			code.includes('permission') ||
			code.includes('auth');
		if (!refused || channels.has(state.social_account_id)) continue;
		channels.set(state.social_account_id, {
			accountId: state.social_account_id,
			platform: state.platform
		});
	}
	return [...channels.values()];
}

export type PostSort = 'recent' | 'oldest' | 'unanswered';

// The listed posts: latest activity first, the longest waiting first, or most
// unanswered first.
export function sortGroups<T extends Item>(groups: readonly PostGroup<T>[], sort: PostSort) {
	const recent = (left: PostGroup<T>, right: PostGroup<T>) =>
		Date.parse(right.latestAt) - Date.parse(left.latestAt);
	const first = ({ threads: [thread] }: PostGroup<T>) =>
		thread ? Date.parse(itemTime(thread.comment)) : 0;
	if (sort === 'oldest') return [...groups].sort((left, right) => first(left) - first(right));
	return [...groups].sort((left, right) =>
		sort === 'unanswered'
			? right.unanswered - left.unanswered || recent(left, right)
			: recent(left, right)
	);
}

export type ThreadShown = '' | 'waiting' | 'replied';

// What of an open post is shown: all of it, what somebody still has to answer,
// or what we answered.
export function shownThreads<T extends Item & Pick<EngagementItem, 'replied_at'>>(
	all: readonly Thread<T>[],
	shown: ThreadShown
): readonly Thread<T>[] {
	if (!shown) return all;
	return all.filter(({ comment, replies }) =>
		shown === 'waiting'
			? [comment, ...replies].some(isUnanswered)
			: replies.some((reply) => reply.is_ours) || Boolean(comment.replied_at)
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
