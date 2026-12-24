import { describe, expect, it } from 'vitest';
import { postMatchesSearch, searchWords } from './post-search.ts';

const trailer = {
	platform: 'youtube',
	title: 'Level 20 trailer',
	settings: {},
	body: '',
	segments: null
};
const instagram = {
	platform: 'instagram',
	title: '',
	settings: {},
	body: 'Swipe for the boss fight',
	segments: null
};
const publication = {
	source_text: 'New levels are out',
	title: '',
	segments: null,
	renditions: [trailer, instagram]
};

describe('post search', () => {
	it('matches every word in the post, a channel version or a video title, ignoring case', () => {
		expect(postMatchesSearch(publication, searchWords('  NEW levels '))).toBe(true);
		expect(postMatchesSearch(publication, searchWords('boss trailer'))).toBe(true);
		expect(postMatchesSearch(publication, searchWords('boss giveaway'))).toBe(false);
	});

	it('searches one channel version when given one', () => {
		expect(postMatchesSearch(publication, searchWords('boss'), trailer)).toBe(false);
		expect(postMatchesSearch(publication, searchWords('boss'), instagram)).toBe(true);
	});

	it('keeps every post for an empty search', () => {
		expect(postMatchesSearch(publication, searchWords('   '))).toBe(true);
	});
});
