import { beforeEach, describe, expect, it, vi } from 'vitest';

// The visit's origin is kept in the module, so every test starts a new visit.
async function visit(browser: { doNotTrack?: string; globalPrivacyControl?: boolean } = {}) {
	vi.resetModules();
	vi.stubGlobal('navigator', browser);
	return import('./sign-up-origin.ts');
}

beforeEach(() => vi.unstubAllGlobals());

describe('sign-up origin', () => {
	it('carries what the website saw into the app', async () => {
		const website = await visit();
		website.rememberArrival(
			new URL('https://postmovo.com/blog/pinterest?utm_source=newsletter&utm_campaign=launch'),
			'https://mail.example.com/inbox'
		);
		const link = website.handOver(
			'https://app.postmovo.com/register?ref=',
			website.currentArrival() ?? {}
		);

		const app = await visit();
		app.rememberArrival(new URL(link.replace('ref=&', '')), 'https://postmovo.com/');
		expect(app.currentArrival()).toEqual({
			source: 'newsletter',
			campaign: 'launch',
			referrer: 'mail.example.com',
			landing_page: '/blog/pinterest'
		});
	});

	it('keeps the first page of the visit', async () => {
		const website = await visit();
		website.rememberArrival(new URL('https://postmovo.com/pricing'), 'https://www.google.com/');
		website.rememberArrival(new URL('https://postmovo.com/'), '');
		expect(website.currentArrival()).toEqual({
			referrer: 'www.google.com',
			landing_page: '/pricing'
		});
	});

	it('knows an ad by the mark its click leaves', async () => {
		const website = await visit();
		expect(
			website.originOf(new URL('https://postmovo.com/?gclid=abc'), 'https://www.google.com/')
		).toMatchObject({ source: 'google', medium: 'cpc' });
	});

	it('does not count its own pages as the site that brought someone', async () => {
		const app = await visit();
		app.rememberArrival(new URL('https://app.postmovo.com/login'), 'https://postmovo.com/blog');
		expect(app.currentArrival()).toEqual({ landing_page: '/login' });
	});

	it('names a friend or an invitation as the source', async () => {
		const friend = await visit();
		friend.rememberArrival(
			new URL('https://app.postmovo.com/register?ref=abcd2345'),
			'https://x.com/'
		);
		expect(friend.currentArrival()).toEqual({ source: 'refer-a-friend', medium: 'referral' });

		const invited = await visit();
		invited.rememberArrival(
			new URL('https://app.postmovo.com/register?redirect=%2Finvite%3Ftoken%3Dabc'),
			''
		);
		expect(invited.currentArrival()).toEqual({ source: 'invitation', medium: 'referral' });
	});

	it('reads nothing when the browser asks not to be tracked', async () => {
		for (const browser of [{ doNotTrack: '1' }, { globalPrivacyControl: true }]) {
			const website = await visit(browser);
			website.rememberArrival(
				new URL('https://postmovo.com/?utm_source=x'),
				'https://www.google.com/'
			);
			expect(website.currentArrival()).toBeUndefined();
		}
	});
});
