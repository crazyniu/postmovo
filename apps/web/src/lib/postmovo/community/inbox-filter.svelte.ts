// What the Inbox lists and what is open in it. The address holds all of it, so
// a view can be saved, and a link opens one post's comments.
import { page } from '$app/state';
import type { SocialAccount } from '#lib/api/client.ts';
import { chosenAccounts, type ChannelGroup } from '../channel-groups/groups.ts';
import { addressList, setAddress } from '../kit/address.ts';
import type { PostSort } from './community.ts';

export type Shown = '' | 'all' | 'answered';

interface Context {
	accounts: readonly SocialAccount[];
	groups: readonly ChannelGroup[];
}

export function createInboxFilter(context: () => Context) {
	const params = $derived(page.url.searchParams);
	const shown = $derived.by((): Shown => {
		const value = params.get('show');
		return value === 'all' || value === 'answered' ? value : '';
	});
	const sort = $derived.by((): PostSort => {
		const value = params.get('sort');
		return value === 'unanswered' || value === 'oldest' ? value : 'recent';
	});
	const platforms = $derived(addressList('platform'));
	const groups = $derived(addressList('groups'));
	const channels = $derived(addressList('channel'));
	const accountIds = $derived(
		chosenAccounts(context().accounts, context().groups, { platforms, groups, accounts: channels })
	);
	const set = (changes: Parameters<typeof setAddress>[0]) => void setAddress(changes);
	return {
		/** Unanswered ones unless asked otherwise. */
		get shown() {
			return shown;
		},
		get platforms() {
			return platforms;
		},
		get groups() {
			return groups;
		},
		get channels() {
			return channels;
		},
		/** The channels these three leave; empty means every one. */
		get accountIds() {
			return accountIds;
		},
		get sort() {
			return sort;
		},
		get active() {
			return (
				shown !== '' ||
				params.has('sort') ||
				Boolean(platforms.length || groups.length || channels.length)
			);
		},
		/** The open entry, and the post it is on when a link names it. */
		get open() {
			return params.get('post') ?? '';
		},
		get openPublication() {
			return params.get('publication') ?? '';
		},
		set,
		show: (key: string, publication = '') => set({ post: key, publication })
	};
}
