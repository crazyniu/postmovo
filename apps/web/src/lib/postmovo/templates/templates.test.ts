import { describe, expect, it } from 'vitest';
import { catalogTemplates, filterCatalog, matchesSearch } from './templates.ts';

describe('template catalogue filter', () => {
	it('narrows by category, network, audience and search together', () => {
		const ids = (filter: Parameters<typeof filterCatalog>[1]) =>
			filterCatalog(catalogTemplates, filter).map((template) => template.id);

		expect(ids({ search: '', category: '', network: '', madeFor: '' })).toHaveLength(
			catalogTemplates.length
		);
		expect(ids({ search: '', category: 'launch', network: '', madeFor: '' })).toEqual([
			'announce',
			'before-after',
			'choose',
			'countdown'
		]);
		// A poll asks people to answer; it is not offered for video-first networks.
		expect(ids({ search: '', category: 'launch', network: 'tiktok', madeFor: '' })).toEqual([
			'announce',
			'before-after',
			'countdown'
		]);
		expect(ids({ search: 'LESSON', category: '', network: '', madeFor: '' })).toEqual(['lesson']);
		expect(ids({ search: '', category: 'launch', network: '', madeFor: 'businesses' })).toEqual([
			'announce',
			'before-after',
			'countdown'
		]);
		expect(ids({ search: 'no such words', category: '', network: '', madeFor: '' })).toEqual([]);
	});

	it('matches search text in any field, ignoring case and outer spaces', () => {
		expect(matchesSearch('  ship ', 'Title', 'We just shipped it')).toBe(true);
		expect(matchesSearch('', 'anything')).toBe(true);
		expect(matchesSearch('owl', 'Title', 'Body')).toBe(false);
	});
});
