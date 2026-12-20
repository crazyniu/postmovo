import { describe, expect, it } from 'vitest';
import { autoSnippetText } from './auto-add.ts';

describe('autoSnippetText', () => {
	it('starts a new post with room to write above the auto-added snippet', () => {
		expect(
			autoSnippetText([
				{ body: '#gamedev', auto_add: false },
				{ body: '\n— Play free at example.com\n', auto_add: true }
			])
		).toBe('\n\n— Play free at example.com');
	});

	it('leaves the post empty when no snippet is added to new posts', () => {
		expect(autoSnippetText([{ body: '#gamedev', auto_add: false }])).toBeUndefined();
		expect(autoSnippetText([])).toBeUndefined();
	});
});
