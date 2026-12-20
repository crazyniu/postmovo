import { describe, expect, it } from 'vitest';
import { curatedFeeds, feedKey } from './curated.ts';

describe('feedKey', () => {
	it('treats scheme, www and a trailing slash as the same feed', () => {
		expect(feedKey('http://www.example.com/feed/')).toBe(feedKey('https://example.com/feed'));
		expect(feedKey('https://example.com/feed')).not.toBe(feedKey('https://example.com/other'));
	});
});

it('lists every suggested feed once', () => {
	const keys = [...curatedFeeds.values()].flat().map((feed) => feedKey(feed.url));
	expect(keys.length).toBeGreaterThan(0);
	expect(new Set(keys).size).toBe(keys.length);
});
