import { describe, expect, it } from 'vitest';
import { matchesTags, nextTagColor, tagHex, tagIndex, tagsFor, type Tag } from './tags.ts';

const tag = (id: string, color: Tag['color']): Tag => ({
	id,
	name: id,
	color,
	post_count: 0,
	idea_count: 0
});

describe('tags', () => {
	it('starts new tags on an unused colour, then wraps', () => {
		expect(nextTagColor([])).toBe('blue');
		expect(nextTagColor([tag('a', 'blue'), tag('b', 'green')])).toBe('pink');
		const all = (['blue', 'green', 'pink', 'amber', 'violet', 'teal', 'red', 'gray'] as const).map(
			(color) => tag(color, color)
		);
		expect(nextTagColor(all)).toBe('blue');
		expect(tagHex('teal')).toBe('#0E9F8E');
	});

	it('indexes assignments and filters by any selected tag', () => {
		const index = tagIndex({
			publications: [
				{ publication_id: 'p1', tag_id: 'a' },
				{ publication_id: 'p1', tag_id: 'b' }
			],
			ideas: [{ item_id: 'i1', tag_id: 'b' }]
		});
		expect(index.posts.get('p1')).toEqual(['a', 'b']);
		expect(index.ideas.get('i1')).toEqual(['b']);
		expect(matchesTags(index.posts.get('p1'), [])).toBe(true);
		expect(matchesTags(index.ideas.get('i1'), ['a'])).toBe(false);
		expect(matchesTags(index.ideas.get('i1'), ['a', 'b'])).toBe(true);
		expect(matchesTags(undefined, ['a'])).toBe(false);
		const tags = [tag('a', 'blue'), tag('b', 'green'), tag('c', 'red')];
		expect(tagsFor(['c', 'a'], tags).map((t) => t.id)).toEqual(['a', 'c']);
	});
});
