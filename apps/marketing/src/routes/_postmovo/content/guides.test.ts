import { beforeAll, describe, expect, test } from 'vitest';
import {
	postmovoAgents,
	postmovoChannels,
	postmovoFeatures,
	postmovoPosts
} from '@openpost/social-images/postmovo-site';
import { featureGuides, guidesFor } from './guides';

const hrefs = (cards: ReturnType<typeof guidesFor>) => cards.map((card) => card.href);

describe('guides on product pages', () => {
	// The first call parses every article, which is setup and not part of a single test's time.
	beforeAll(() => void guidesFor('channels', 'instagram'), 60_000);

	test('a channel with many articles shows six, those about it by name first', () => {
		const guides = hrefs(guidesFor('channels', 'instagram'));
		expect(guides).toHaveLength(6);
		expect(guides.every((href) => href.includes('instagram'))).toBe(true);
	});

	test('a channel no article is about still leads to three different guides', () => {
		const guides = hrefs(guidesFor('channels', 'dribbble'));
		expect(new Set(guides).size).toBe(3);
	});

	test('an address part has to match as a whole word: x is not in "exit" or "mix"', () => {
		expect(hrefs(guidesFor('channels', 'x'))[0]).toBe('/blog/how-to-schedule-posts-on-x');
	});

	test('every page has guides, and the hand-picked ones are published', { timeout: 30_000 }, () => {
		const out = new Set(postmovoPosts.map((post) => post.slug));
		expect(Object.keys(featureGuides).sort()).toEqual(
			postmovoFeatures.map((feature) => feature.slug).sort()
		);
		for (const slugs of Object.values(featureGuides)) {
			expect(slugs.filter((slug) => !out.has(slug))).toEqual([]);
		}
		for (const { slug } of postmovoChannels) {
			expect(guidesFor('channels', slug).length, slug).toBeGreaterThanOrEqual(3);
		}
		for (const { slug } of postmovoAgents) {
			expect(guidesFor('agents', slug).length, slug).toBe(3);
		}
	});
});
