// The Posts page's search and filters. The address holds them all, so a view
// can be saved, shared and returned to; the calendar uses the same ones.
import { page } from '$app/state';
import type { SocialAccount } from '#lib/api/client.ts';
import { readLocalStorage, writeLocalStorage } from '#lib/safe-storage.ts';
import { groupAccountIds, type ChannelGroup } from '../channel-groups/groups.ts';
import { createAddressSearch } from '../kit/address-search.svelte.ts';
import { addressList, setAddress } from '../kit/address.ts';
import { matchesTags } from '../tags/tags.ts';
import {
	channelSelection,
	channelSelectionParams,
	type ChannelSelection
} from './channel-filter.ts';
import { postMatchesSearch, searchWords } from './post-search.ts';
import { postStates, statusesFromURL } from './post-status.ts';
import {
	inDateRange,
	platformChannels,
	postDate,
	postDateRange,
	postSort,
	type PostSort
} from './post-views.ts';
import type { Publication, Rendition } from './queue.ts';

interface Context {
	workspaceId: string;
	accounts: readonly SocialAccount[];
	groups: readonly ChannelGroup[];
	tagsOf: (postId: string) => readonly string[] | undefined;
	timeZone: string;
	weekStartsOn: number;
	/** The grid and the table keep to a range of dates; the calendar has its own. */
	dated: boolean;
}

export function createPostsFilter(context: () => Context) {
	const params = $derived(page.url.searchParams);
	const set = (changes: Parameters<typeof setAddress>[0]) => void setAddress(changes);

	const statuses = $derived(statusesFromURL(page.url));
	const sources = $derived(addressList('source'));
	const groupIds = $derived(addressList('groups'));
	const tagIds = $derived(addressList('tags'));
	const platforms = $derived(addressList('platform'));
	const range = $derived(context().dated ? postDateRange(page.url) : '');
	const sortKey = $derived(`postmovo.publish.sort.${context().workspaceId}`);
	const sort = $derived(postSort(page.url, readLocalStorage(sortKey)));
	const pickedAccounts = $derived(channelSelection(page.url));

	// The accounts left by the picked ones, their groups and networks; null is all of them.
	const accounts = $derived.by((): ChannelSelection => {
		const { accounts: every, groups } = context();
		let kept = platformChannels(every, platforms, pickedAccounts);
		if (groupIds.length) {
			const inGroups = new Set(
				groups.filter((group) => groupIds.includes(group.id)).flatMap(groupAccountIds)
			);
			kept = (kept ?? every.map((account) => account.id)).filter((id) => inGroups.has(id));
		}
		return kept;
	});
	const shows = (rendition: Pick<Rendition, 'social_account_id'>) =>
		!accounts || accounts.includes(rendition.social_account_id);

	const search = createAddressSearch();
	const words = $derived(searchWords(search.words));

	const active = $derived(
		Boolean(statuses.length || sources.length || tagIds.length || words.length || accounts || range)
	);

	/** Everything but the accounts and the state, which the calendar looks at for each network. */
	function matchesPost(post: Publication): boolean {
		return (
			matchesTags(context().tagsOf(post.id), tagIds) &&
			(postMatchesSearch(post, words) || post.id === search.words.trim()) &&
			(!sources.length || sources.includes(post.creation_source))
		);
	}
	function matches(post: Publication, now: Date): boolean {
		if (!matchesPost(post)) return false;
		if (accounts && !(post.renditions ?? []).some(shows)) return false;
		if (statuses.length) {
			const states = postStates(post, shows);
			if (!statuses.some((status) => states.has(status))) return false;
		}
		const { timeZone, weekStartsOn } = context();
		return inDateRange(postDate(post), range, now, timeZone, weekStartsOn);
	}

	/** The calendar shows a network of a post, not the post, so it is asked about each. */
	function matchesNetwork(post: Publication, rendition: Rendition): boolean {
		if (!shows(rendition) || !matchesPost(post)) return false;
		if (!statuses.length) return true;
		const states = postStates(post, (item) => item === rendition);
		// Partly published is said of the whole post.
		if (statuses.includes('partly') && postStates(post, shows).has('partly')) return true;
		return statuses.some((status) => states.has(status));
	}

	return {
		get search() {
			return search.words;
		},
		set search(value: string) {
			search.words = value;
		},
		get statuses() {
			return statuses;
		},
		get sources() {
			return sources;
		},
		get groupIds() {
			return groupIds;
		},
		get tagIds() {
			return tagIds;
		},
		get platforms() {
			return platforms;
		},
		get range() {
			return range;
		},
		get sort() {
			return sort;
		},
		get pickedAccounts() {
			return pickedAccounts;
		},
		get accounts() {
			return accounts;
		},
		/** Whether anything narrows the list. */
		get active() {
			return active;
		},
		shows,
		matches,
		matchesPost,
		matchesNetwork,
		set,
		/** The order is kept for the next visit. */
		setSort(value: PostSort) {
			writeLocalStorage(sortKey, value);
			set({ sort: value });
		},
		setStatuses(values: readonly string[]) {
			// The former tabs and the calendar's choice give way to it.
			set({ status: values, tab: '', posts: '' });
		},
		setAccounts(ids: readonly string[]) {
			const every = context().accounts.map((account) => account.id);
			set({ ...channelSelectionParams(ids.length ? ids : every, every) });
		},
		clear() {
			search.words = '';
			set({
				q: '',
				status: '',
				tab: '',
				posts: '',
				source: '',
				groups: '',
				channel: '',
				channels: '',
				tags: '',
				platform: '',
				when: ''
			});
		}
	};
}
export type PostsFilter = ReturnType<typeof createPostsFilter>;
