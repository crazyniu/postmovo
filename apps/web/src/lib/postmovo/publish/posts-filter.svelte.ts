// The Posts page's search and filters. The address holds them all, so a view
// can be saved, shared and returned to; the calendar uses the same ones.
import { goto } from '$app/navigation';
import { page } from '$app/state';
import type { SocialAccount } from '#lib/api/client.ts';
import { groupAccountIds, type ChannelGroup } from '../channel-groups/groups.ts';
import { matchesTags } from '../tags/tags.ts';
import {
	channelSelection,
	channelSelectionParams,
	type ChannelSelection
} from './channel-filter.ts';
import { postMatchesSearch, searchWords } from './post-search.ts';
import { postStates, statusesFromURL } from './post-status.ts';
import { inDateRange, platformChannels, postDate, postDateRange, postSort } from './post-views.ts';
import type { Publication, Rendition } from './queue.ts';

interface Context {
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
	const listed = (name: string) => (params.get(name) ?? '').split(',').filter(Boolean);
	function set(changes: Record<string, string | readonly string[]>) {
		const url = new URL(page.url.href);
		for (const [key, value] of Object.entries(changes)) {
			const text = [value].flat().join(',');
			if (text) url.searchParams.set(key, text);
			else url.searchParams.delete(key);
		}
		void goto(url, { replace: true, reset: false });
	}

	const statuses = $derived(statusesFromURL(page.url));
	const sources = $derived(listed('source'));
	const groupIds = $derived(listed('groups'));
	const tagIds = $derived(listed('tags'));
	const platform = $derived(params.get('platform') ?? '');
	const range = $derived(context().dated ? postDateRange(page.url) : '');
	const sort = $derived(postSort(page.url));
	const pickedAccounts = $derived(channelSelection(page.url));

	// The accounts left by the picked ones, their groups and one network; null is all of them.
	const accounts = $derived.by((): ChannelSelection => {
		const { accounts: every, groups } = context();
		let kept = platformChannels(every, platform, pickedAccounts);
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

	// Search filters as the words are typed; the address keeps them once typing pauses.
	let search = $state(page.url.searchParams.get('q') ?? '');
	const words = $derived(searchWords(search));
	$effect(() => {
		const value = search.trim();
		if (value === (page.url.searchParams.get('q') ?? '')) return;
		const pause = setTimeout(() => set({ q: value }), 400);
		return () => clearTimeout(pause);
	});

	const active = $derived(
		Boolean(statuses.length || sources.length || tagIds.length || words.length || accounts || range)
	);

	/** Everything but the accounts and the state, which the calendar looks at for each network. */
	function matchesPost(post: Publication): boolean {
		return (
			matchesTags(context().tagsOf(post.id), tagIds) &&
			(postMatchesSearch(post, words) || post.id === search.trim()) &&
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
		return statuses.some((status) => states.has(status));
	}

	return {
		get search() {
			return search;
		},
		set search(value: string) {
			search = value;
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
		get platform() {
			return platform;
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
		setStatuses(values: readonly string[]) {
			// The former tabs and the calendar's choice give way to it.
			set({ status: values, tab: '', posts: '' });
		},
		setAccounts(ids: readonly string[]) {
			const every = context().accounts.map((account) => account.id);
			set({ ...channelSelectionParams(ids.length ? ids : every, every) });
		},
		clear() {
			search = '';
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
