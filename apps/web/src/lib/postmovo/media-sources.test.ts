import { describe, expect, it } from 'vitest';
import { mediaSources } from './media-sources.ts';

describe('mediaSources', () => {
	it('offers nothing extra until visibility loads', () => {
		expect(Object.values(mediaSources(undefined)).some(Boolean)).toBe(false);
	});

	it('keeps free stock for customers while creative tools and Studio stay hidden', () => {
		expect(mediaSources(['creative_tools', 'studio'])).toEqual({
			camera: false,
			stock: true,
			meme: false,
			template: false,
			design: false,
			video: false
		});
	});

	it('hides stock on its own and shows everything to the admin', () => {
		expect(mediaSources(['stock_media']).stock).toBe(false);
		expect(Object.values(mediaSources([])).every(Boolean)).toBe(true);
	});
});
