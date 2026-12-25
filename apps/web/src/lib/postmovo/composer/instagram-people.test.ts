import { expect, it } from 'vitest';
import { instagramUsername, taggedNames, withTaggedNames } from './instagram-people.ts';

it.each([
	['@ana.lima', 'ana.lima'],
	[' ana_1 ', 'ana_1'],
	['ana@example.com', undefined],
	['ana lima', undefined],
	['a'.repeat(31), undefined],
	['@', undefined]
])('reads %j as %j', (text, name) => {
	expect(instagramUsername(text)).toBe(name);
});

it('gives every new name its own place and leaves the others where they are', () => {
	const first = withTaggedNames('[{"username":"ana","x":0.1,"y":0.2}]', ['ana', 'ben', 'eva']);
	expect(JSON.parse(first)).toEqual([
		{ username: 'ana', x: 0.1, y: 0.2 },
		{ username: 'ben', x: 0.5, y: 0.4 },
		{ username: 'eva', x: 0.5, y: 0.6 }
	]);
	expect(taggedNames(first)).toEqual(['ana', 'ben', 'eva']);
	expect(withTaggedNames(first, [])).toBe('');
	expect(taggedNames('not json')).toEqual([]);
});
