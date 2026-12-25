// What the Analytics page shows: its range, networks, groups, accounts and
// tags. The address holds them, so a view can be saved, shared and returned to.
import { page } from '$app/state';
import type { SocialAccount } from '#lib/api/client.ts';
import { getPlatformKey } from '#lib/utils.ts';
import { groupAccountIds, type ChannelGroup } from '../channel-groups/groups.ts';
import { addressList, setAddress } from '../kit/address.ts';
import { rangeFilters, rangeFromURL, type RangeSelection } from './insights.ts';

interface Context {
	accounts: readonly SocialAccount[];
	groups: readonly ChannelGroup[];
	timeZone: string;
}

/** Stands for "no account": the choices together leave none. */
const none = 'none';

export function createInsightsFilter(context: () => Context) {
	const set = (changes: Parameters<typeof setAddress>[0]) => void setAddress(changes);

	const selection = $derived(rangeFromURL(page.url));
	const range = $derived(rangeFilters(selection, context().timeZone));
	const platforms = $derived(addressList('platform'));
	const groups = $derived(addressList('groups'));
	const accounts = $derived(addressList('channel'));
	const tags = $derived(addressList('tags'));

	/** The accounts all choices leave; empty means every one. */
	const accountIds = $derived.by((): string[] => {
		if (!platforms.length && !groups.length) return accounts;
		const inGroups = new Set(
			context()
				.groups.filter((group) => groups.includes(group.id))
				.flatMap(groupAccountIds)
		);
		const kept = context().accounts.filter(
			(account) =>
				(!platforms.length || platforms.includes(getPlatformKey(account.platform))) &&
				(!groups.length || inGroups.has(account.id)) &&
				(!accounts.length || accounts.includes(account.id))
		);
		return kept.length ? kept.map((account) => account.id) : [none];
	});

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
