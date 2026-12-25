// What the Analytics page says about each channel by itself.
import type { components } from '#lib/api/types.js';

type Schemas = components['schemas'];
type Account = Pick<
	Schemas['AccountOverview'],
	| 'id'
	| 'platform'
	| 'metrics'
	| 'follower_delta'
	| 'missing_account_scopes'
	| 'missing_content_scopes'
>;
export type ChannelTotal = {
	id: string;
	platform: string;
	followers?: number;
	gained?: number;
	/** In percent of the followers at the start. */
	growth?: number;
	posts: number;
};

/** The shown channels, the one with the most followers first; none chosen means every one. */
export function channelTotals(
	accounts: readonly Account[],
	posts: readonly Pick<Schemas['PostChannel'], 'account_id' | 'published'>[],
	shown: readonly string[]
): ChannelTotal[] {
	const published = new Map(posts.map((channel) => [channel.account_id, channel.published]));
	return accounts
		.filter((account) => !shown.length || shown.includes(account.id))
		.map((account) => {
			const followers: number | undefined = account.metrics.followers;
			const gained = followers === undefined ? undefined : account.follower_delta;
			const before = (followers ?? 0) - (gained ?? 0);
			return {
				id: account.id,
				platform: account.platform,
				followers,
				gained,
				growth: gained === undefined || before <= 0 ? undefined : (gained / before) * 100,
				posts: published.get(account.id) ?? 0
			};
		})
		.toSorted((a, b) => (b.followers ?? -1) - (a.followers ?? -1) || b.posts - a.posts);
}

/** Channels whose numbers PostMovo may not read until they are connected again. */
export const withoutPermission = (accounts: readonly Account[]) =>
	accounts.filter(
		(account) =>
			(account.missing_account_scopes ?? []).length > 0 ||
			(account.missing_content_scopes ?? []).length > 0
	);
