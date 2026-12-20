import { describe, expect, test } from 'vitest';
import { marketingRouteManifest } from '@openpost/social-images';
import { freeChannels, planMonthly, volumeBands } from './pricing';
import { structuredDataForPage } from './structured-data';

function graph(path: string) {
	const entry = marketingRouteManifest.find((route) => route.path === path);
	if (!entry) throw new Error(`No route for ${path}`);
	return structuredDataForPage(entry)['@graph'];
}
const types = (path: string) => graph(path).flatMap((node) => node['@type']);

describe('structured data', () => {
	test('a blog post is an article with its category, and a topic page is only a list', () => {
		const post = '/blog/schedule-youtube-shorts-with-claude';
		expect(graph(post).find((node) => node['@type'] === 'BlogPosting')).toMatchObject({
			articleSection: 'AI agents',
			keywords: 'AI agents, YouTube, Video, Claude'
		});
		expect(types(post)).toContain('BreadcrumbList');

		expect(types('/blog/topic/ai-agents')).toContain('ItemList');
		expect(types('/blog/topic/ai-agents')).not.toContain('BlogPosting');
	});

	test('the pricing page offers the free plan and both paid plans at their lowest rate', () => {
		const software = graph('/pricing').find((node) =>
			[node['@type']].flat().includes('SoftwareApplication')
		);
		expect(software).toMatchObject({ offers: [{ price: '0' }, { price: '5' }, { price: '10' }] });
	});
});

describe('prices', () => {
	test('follow the plan source: three free channels, two months off a year, cheaper bands', () => {
		expect(freeChannels).toBe(3);
		expect(planMonthly('essentials', 1, 'monthly')).toBe(6);
		expect(planMonthly('essentials', 1, 'yearly')).toBe(5);
		expect(planMonthly('team', 3, 'yearly')).toBe(30);
		expect(volumeBands.map((band) => [band.label, band.essentials, band.team])).toEqual([
			['1–10', 6, 12],
			['11–25', 4, 4],
			['26–50', 3, 3],
			['51+', 1, 2]
		]);
	});

	test('the pricing title names the same starting price as the page', () => {
		const pricing = marketingRouteManifest.find((route) => route.path === '/pricing');
		expect(pricing?.title).toContain(`free for ${freeChannels} channels`);
		expect(pricing?.title).toContain(`from $${planMonthly('essentials', 1, 'yearly')} per channel`);
	});
});
