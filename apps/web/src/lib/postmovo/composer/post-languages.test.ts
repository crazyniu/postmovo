import { describe, expect, it } from 'vitest';
import { postLanguages } from './post-languages.ts';

const label = (options: ReturnType<typeof postLanguages>, value: string) =>
	options.find((option) => option.value === value)?.label;

describe('postLanguages', () => {
	it('names every language in the language of the reader, whose own comes first', () => {
		const german = postLanguages('bluesky', 'de');
		expect(german[0]).toEqual({ value: 'de', label: 'Deutsch' });
		expect(label(german, 'fr')).toBe('Französisch');
		expect(postLanguages('bluesky', 'es')[0]).toEqual({ value: 'es', label: 'Español' });
		expect(german.length).toBeGreaterThan(150);
	});

	it('sorts the others by name', () => {
		const names = postLanguages('bluesky', 'en')
			.slice(1)
			.map((option) => option.label);
		expect(names).toEqual(names.toSorted(new Intl.Collator('en').compare));
	});

	it.each([
		['mastodon', 'zh-TW', 'zh-TW'],
		['mastodon', 'zh', 'zh-CN'],
		['peertube', 'zh-TW', 'zh-Hant'],
		['peertube', 'zh', 'zh-Hans'],
		['bluesky', 'zh-TW', 'zh'],
		['youtube', 'pt-BR', 'pt-BR'],
		['bluesky', 'pt-BR', 'pt']
	])('starts on %s with the code the network has for %s', (platform, reader, code) => {
		expect(postLanguages(platform, reader)[0]?.value).toBe(code);
	});

	it('shows one name once', () => {
		for (const platform of ['mastodon', 'peertube', 'bluesky']) {
			const labels = postLanguages(platform, 'en').map((option) => option.label);
			expect(new Set(labels).size).toBe(labels.length);
		}
	});

	it('keeps a language that was written by hand', () => {
		const options = postLanguages('mastodon', 'en', ['en-GB', 'not a code']);
		expect(label(options, 'en-GB')).toBe('British English');
		expect(label(options, 'not a code')).toBe('not a code');
	});
});
