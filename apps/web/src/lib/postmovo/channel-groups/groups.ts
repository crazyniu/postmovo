// PostMovo fork: channel groups are upstream Social Sets shown the way Buffer
// shows its channel groups: a name and the channels in it.
import type { SocialAccount } from '#lib/api/client.ts';
import type { components } from '#lib/api/types.js';
import { getPlatformKey } from '#lib/utils.ts';

export type ChannelGroup = components['schemas']['SocialSetResponse'];
type GroupAccountInput = components['schemas']['SocialSetAccountInput'];

// The accounts to save for a group, in the chosen order. A channel that was
// already in the group keeps the defaults saved with it, so renaming or
// adding a channel never drops a format or setting chosen elsewhere.
export function groupAccountsInput(
	existing: ChannelGroup | undefined,
	accountIds: readonly string[]
): GroupAccountInput[] {
	const kept = new Map(
		(existing?.accounts ?? []).map((account) => [account.social_account_id, account])
	);
	return accountIds.map((id) => {
		const previous = kept.get(id);
		if (!previous) return { social_account_id: id };
		return {
			social_account_id: id,
			default_output_profile: previous.default_output_profile,
			default_settings: previous.default_settings,
			default_segment_settings: previous.default_segment_settings
		};
	});
}

export function groupAccountIds(group: ChannelGroup): string[] {
	return (group.accounts ?? []).map((account) => account.social_account_id);
}

/** Stands for "no channel": the choices together leave none. */
const none = 'none';

// The channels a page's choices of networks, groups and channels leave. Empty
// means every one.
export function chosenAccounts(
	accounts: readonly Pick<SocialAccount, 'id' | 'platform'>[],
	groups: readonly ChannelGroup[],
	chosen: { platforms: readonly string[]; groups: readonly string[]; accounts: string[] }
): string[] {
	if (!chosen.platforms.length && !chosen.groups.length) return chosen.accounts;
	const inGroups = new Set(
		groups.filter((group) => chosen.groups.includes(group.id)).flatMap(groupAccountIds)
	);
	const kept = accounts.filter(
		(account) =>
			(!chosen.platforms.length || chosen.platforms.includes(getPlatformKey(account.platform))) &&
			(!chosen.groups.length || inGroups.has(account.id)) &&
			(!chosen.accounts.length || chosen.accounts.includes(account.id))
	);
	return kept.length ? kept.map((account) => account.id) : [none];
}

// The group whose channels are exactly the selected ones, if any, so the
// composer names the group only while the selection still matches it.
export function matchingGroup(
	groups: readonly ChannelGroup[],
	selectedIds: readonly string[]
): ChannelGroup | undefined {
	const selected = new Set(selectedIds);
	return groups.find((group) => {
		const ids = groupAccountIds(group);
		return ids.length === selected.size && ids.every((id) => selected.has(id));
	});
}
