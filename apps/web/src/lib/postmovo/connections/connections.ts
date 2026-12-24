// The list on Connections: what a search and the filters leave of it.
import type { SocialAccount } from '#lib/api/client.ts';
import { channelNeedsReconnect } from '#lib/postmovo/shell.ts';
import { getPlatformName, socialAccountHandle, socialAccountName } from '#lib/utils.ts';
import { groupAccountIds, type ChannelGroup } from '../channel-groups/groups.ts';
import { networkType } from './network-types.ts';

export type ConnectionStatus = 'connected' | 'reconnect' | 'paused';

export interface ConnectionFilter {
	search: string;
	/** A group's id; empty for all. */
	group: string;
	statuses: readonly string[];
	types: readonly string[];
	platforms: readonly string[];
}

export const everyConnection: ConnectionFilter = {
	search: '',
	group: '',
	statuses: [],
	types: [],
	platforms: []
};

export function connectionStatus(
	account: SocialAccount,
	paused: ReadonlySet<string>
): ConnectionStatus {
	if (channelNeedsReconnect(account)) return 'reconnect';
	return paused.has(account.id) ? 'paused' : 'connected';
}

/** The groups an account is in, in the order of the groups. */
export function accountGroups(groups: readonly ChannelGroup[], accountId: string): ChannelGroup[] {
	return groups.filter((group) => groupAccountIds(group).includes(accountId));
}

export function filterConnections(
	accounts: readonly SocialAccount[],
	groups: readonly ChannelGroup[],
	paused: ReadonlySet<string>,
	filter: ConnectionFilter
): SocialAccount[] {
	const wanted = filter.search.trim().toLocaleLowerCase();
	const group = groups.find((candidate) => candidate.id === filter.group);
	const members = group ? new Set(groupAccountIds(group)) : undefined;
	const passes = (chosen: readonly string[], value: string) =>
		chosen.length === 0 || chosen.includes(value);
	return accounts.filter((account) => {
		if (members && !members.has(account.id)) return false;
		if (!passes(filter.statuses, connectionStatus(account, paused))) return false;
		if (!passes(filter.types, networkType(account.platform))) return false;
		if (!passes(filter.platforms, account.platform)) return false;
		if (!wanted) return true;
		return [
			socialAccountName(account),
			socialAccountHandle(account),
			getPlatformName(account.platform),
			account.id
		].some((text) => text.toLocaleLowerCase().includes(wanted));
	});
}
