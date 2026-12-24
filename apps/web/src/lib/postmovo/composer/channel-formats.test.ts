import { expect, it } from 'vitest';
import type { SocialAccount } from '#lib/api/client.ts';
import { channelFormats } from './channel-formats.ts';

type Capabilities = Parameters<typeof channelFormats>[1];
type Format = NonNullable<Capabilities[string]['available_formats']>[number];

// SAFETY: the rows read only these fields of an account.
const account = (platform: string) => ({ id: platform, platform }) as SocialAccount;
const format = (output_profile: string, compatible = true): Format => ({
	output_profile,
	profile: output_profile,
	label: output_profile,
	compatible
});
const offered = (list: ReturnType<typeof channelFormats>) =>
	list.map(({ account: { id }, current, options }) => [
		id,
		current,
		options.map(({ value }) => value)
	]);

const accounts = [account('instagram'), account('youtube'), account('x')];
const capabilities: Capabilities = {
	instagram: {
		output_profile: 'instagram.reel',
		available_formats: [
			format('instagram.feed', false),
			format('instagram.carousel'),
			format('instagram.reel'),
			format('instagram.story')
		]
	},
	youtube: {
		output_profile: 'youtube.short',
		available_formats: [format('youtube.video'), format('youtube.short')]
	},
	x: { output_profile: 'x.post', available_formats: [format('x.post')] }
};

it('offers only the forms a file can take, where a network has more than one', () => {
	expect(offered(channelFormats(accounts, capabilities, {}, 1))).toEqual([
		['instagram', 'instagram.reel', ['instagram.reel', 'instagram.story']],
		// YouTube decides by the shape and length of the video.
		['youtube', 'youtube.short', ['youtube.short']]
	]);
	expect(channelFormats(accounts, capabilities, {}, 0)).toEqual([]);
});

it('offers a carousel once there is something to swipe, and keeps the chosen form', () => {
	const chosen = { instagram: 'instagram.story' };
	expect(offered(channelFormats([accounts[0]], capabilities, chosen, 2))).toEqual([
		['instagram', 'instagram.story', ['instagram.carousel', 'instagram.reel', 'instagram.story']]
	]);
});
