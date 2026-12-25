// What the Analytics page shows: its range, networks, groups, accounts and
// tags. The address holds them, so a view can be saved, shared and returned to.
import { page } from '$app/state';
import type { SocialAccount } from '#lib/api/client.ts';
import { chosenAccounts, type ChannelGroup } from '../channel-groups/groups.ts';
import { addressList, setAddress } from '../kit/address.ts';
import { rangeFilters, rangeFromURL, type RangeSelection } from './insights.ts';

interface Context {
	accounts: readonly SocialAccount[];
	groups: readonly ChannelGroup[];
	timeZone: string;
}

export function createInsightsFilter(context: () => Context) {
	const set = (changes: Parameters<typeof setAddress>[0]) => void setAddress(changes);

	const selection = $derived(rangeFromURL(page.url));
	const range = $derived(rangeFilters(selection, context().timeZone));
	const platforms = $derived(addressList('platform'));
	const groups = $derived(addressList('groups'));
	const accounts = $derived(addressList('channel'));
	const tags = $derived(addressList('tags'));

	/** The accounts all choices leave; empty means every one. */
	const accountIds = $derived(
		chosenAccounts(context().accounts, context().groups, { platforms, groups, accounts })
	);

	return {
		get selection() {
			return selection;
		},
		get range() {
			return range;
		},
		get platforms() {
			return platforms;
		},
		get groups() {
			return groups;
		},
		get accounts() {
			return accounts;
		},
		get tags() {
			return tags;
		},
		get accountIds() {
			return accountIds;
		},
		/** Whether anything but the range narrows the numbers. */
		get active() {
			return Boolean(platforms.length || groups.length || accounts.length || tags.length);
		},
		set,
		setRange(next: RangeSelection) {
			set({ range: next.range === '30' ? '' : next.range, from: next.from, to: next.to });
		},
		clear() {
			set({ platform: '', groups: '', channel: '', tags: '' });
		}
	};
}
export type InsightsFilter = ReturnType<typeof createInsightsFilter>;
