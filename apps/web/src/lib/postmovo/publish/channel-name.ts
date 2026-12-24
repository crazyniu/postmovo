// PostMovo fork: how the queue names a channel. A post remembers the name and
// picture of its channel, so both stay after the channel is disconnected.
import type { SocialAccount } from '#lib/api/client.ts';
import { formatSocialAccountName, getPlatformName } from '#lib/utils.ts';
import type { Rendition } from './queue.ts';

type NamedAccount = Pick<SocialAccount, 'platform' | 'account_username' | 'slug'> &
	Partial<Pick<SocialAccount, 'alias' | 'account_avatar_url'>>;

interface NamedChannel {
	name: string;
	avatarUrl: string | undefined;
}

export function channelName(account: NamedAccount): string {
	return (
		formatSocialAccountName(account.account_username, account.platform, account.alias) ||
		account.slug ||
		getPlatformName(account.platform)
	);
}

export function renditionChannel(
	rendition: Pick<Rendition, 'platform' | 'account'>,
	account: NamedAccount | undefined
): NamedChannel {
	if (account) {
		return { name: channelName(account), avatarUrl: account.account_avatar_url || undefined };
	}
	const kept = rendition.account;
	// The kept name is the customer's own one, or the handle with an @ in front.
	const ownName = kept && !kept.display_name.startsWith('@') ? kept.display_name : '';
	const handle = formatSocialAccountName(kept?.username, rendition.platform);
	return {
		name:
			(ownName === rendition.platform ? '' : ownName) ||
			handle ||
			getPlatformName(rendition.platform),
		avatarUrl: kept?.avatar_url || undefined
	};
}
