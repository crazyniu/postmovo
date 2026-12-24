import { expect, it } from 'vitest';
import { channelName, renditionChannel } from './channel-name.ts';

const kept = (display_name: string, username = '') => ({
	platform: 'wordpress',
	display_name,
	username,
	avatar_url: 'https://cdn.example/site.png'
});

it('keeps the name and picture of a channel that was disconnected', () => {
	expect(
		renditionChannel(
			{ platform: 'wordpress', account: kept('@blog.example.com', 'blog.example.com') },
			undefined
		)
	).toEqual({ name: 'blog.example.com', avatarUrl: 'https://cdn.example/site.png' });
	expect(
		renditionChannel({ platform: 'wordpress', account: kept('Our blog') }, undefined).name
	).toBe('Our blog');
});

it('never shows the internal name of a network', () => {
	expect(renditionChannel({ platform: 'peertube' }, undefined).name).toBe('PeerTube');
	expect(
		renditionChannel({ platform: 'wordpress', account: kept('wordpress') }, undefined)
	).toEqual({ name: 'WordPress', avatarUrl: 'https://cdn.example/site.png' });
	expect(channelName({ platform: 'devto', account_username: '', slug: '' })).toBe('DEV');
});

it('uses the connected channel while there is one', () => {
	const account = { platform: 'x', account_username: 'maker', slug: 'maker-x', alias: 'Main' };
	expect(channelName(account)).toBe('Main');
	expect(channelName({ ...account, alias: '' })).toBe('@maker');
	expect(renditionChannel({ platform: 'x', account: kept('Old name') }, account).name).toBe('Main');
});
