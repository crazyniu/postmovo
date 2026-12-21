import { describe, expect, it } from 'vitest';
import { optionLabel, plainWords, settingText } from './option-labels.ts';

describe('option labels', () => {
	it('writes raw tokens as plain words', () => {
		expect(plainWords('SELF_ONLY')).toBe('Self only');
		expect(plainWords('content_posting_method')).toBe('Content posting method');
	});

	it('names the TikTok posting methods', () => {
		expect(optionLabel('content_posting_method', 'DIRECT_POST')).toBe('Post directly');
		expect(optionLabel('content_posting_method', 'UPLOAD')).toBe('Send to TikTok inbox');
		expect(optionLabel('other', 'DIRECT_POST')).toBe('Direct post');
		expect(optionLabel('category', 'Film & Animation')).toBe('Film & Animation');
		expect(optionLabel('category', 'gaming')).toBe('gaming');
	});

	it('shows stored values in words and skips nested data', () => {
		expect(settingText('made_for_kids').parse(false)).toBe('No');
		expect(settingText('privacy').parse('unlisted')).toBe('Unlisted');
		expect(settingText('tags').parse(['puzzle', 'cozy_game'])).toBe('puzzle, cozy_game');
		expect(settingText('title').parse('  ')).toBe('');
		expect(settingText('poll').safeParse({ options: [] }).success).toBe(false);
	});
});
