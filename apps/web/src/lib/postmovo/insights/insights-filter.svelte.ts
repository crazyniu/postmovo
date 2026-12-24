// What the Analytics page shows: its range, networks, groups, accounts and
// tags. The address holds them, so a view can be saved, shared and returned to.
import { goto } from '$app/navigation';
import { page } from '$app/state';
import type { SocialAccount } from '#lib/api/client.ts';
import { getPlatformKey } from '#lib/utils.ts';
import { groupAccountIds, type ChannelGroup } from '../channel-groups/groups.ts';
import { rangeFilters, rangeFromURL, type RangeSelection } from './insights.ts';

interface Context {
	accounts: readonly SocialAccount[];
	groups: readonly ChannelGroup[];
	timeZone: string;
}

/** Stands for "no account": the choices together leave none. */
const none = 'none';

export function createInsightsFilter(context: () => Context) {
	const listed = (name: string) =>
		(page.url.searchParams.get(name) ?? '').split(',').filter(Boolean);
	function set(changes: Record<string, string | readonly string[]>) {
		const url = new URL(page.url.href);
		for (const [key, value] of Object.entries(changes)) {
			const text = [value].flat().join(',');
			if (text) url.searchParams.set(key, text);
			else url.searchParams.delete(key);
		}
		void goto(url, { replace: true, reset: false });
	}

	const selection = $derived(rangeFromURL(page.url));
	const range = $derived(rangeFilters(selection, context().timeZone));
	const platforms = $derived(listed('platform'));
	const groups = $derived(listed('groups'));
	const accounts = $derived(listed('channel'));
	const tags = $derived(listed('tags'));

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
