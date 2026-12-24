import type { SocialAccount } from '#lib/api/client.ts';
import type { components } from '#lib/api/types.js';
import { getPlatformKey } from '#lib/utils.ts';

type Capability = Pick<
	components['schemas']['ResolvedAccountCapability'],
	'output_profile' | 'available_formats'
>;

/** Networks where the same file can go out in more than one form. */
const formatNetworks = new Set(['instagram', 'facebook', 'youtube']);

export interface ChannelFormat {
	account: SocialAccount;
	current: string;
	/** What the author can choose, or the one form the network decides on. */
	options: Array<{ value: string; label: string }>;
}

/** The form each channel gives the attached files, with the other forms it allows. */
export function channelFormats(
	accounts: readonly SocialAccount[],
	capabilities: Readonly<Record<string, Capability>>,
	requested: Readonly<Record<string, string>>,
	files: number
): ChannelFormat[] {
	if (files === 0) return [];
	return accounts.flatMap((account) => {
		const network = getPlatformKey(account.platform);
		const capability = capabilities[account.id];
		if (!capability || !formatNetworks.has(network)) return [];
		const current = requested[account.id] || capability.output_profile;
		const options = (capability.available_formats ?? [])
			.filter(({ output_profile: profile, compatible }) => {
				if (profile === current) return true;
				// YouTube makes a Short of every short vertical video; there is nothing to choose.
				if (!compatible || network === 'youtube') return false;
				return files > 1 || !profile.endsWith('.carousel');
			})
			.map((format) => ({ value: format.output_profile, label: format.label }));
		return options.some(({ value }) => value === current) ? [{ account, current, options }] : [];
	});
}
