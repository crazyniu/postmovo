import { describe, expect, it } from 'vitest';
import { joinPostText } from '@openpost/platform-text/mentions';
import { linksInPart, splitText, threadSplitKey } from './split-text';

const letters = (text: string) => [...text].length;
const bodies = (body: string, limit: number) =>
	splitText({ body }, limit, letters).map((part) => part.body);

describe('splitText', () => {
	it('leaves a text that fits alone', () => {
		expect(bodies('One post.', 20)).toEqual(['One post.']);
	});
	it('cuts between paragraphs first', () => {
		expect(bodies('First thing here.\n\nSecond thing. And more.', 30)).toEqual([
			'First thing here.',
			'Second thing. And more.'
		]);
	});
	it('cuts between sentences when a paragraph is too long', () => {
		expect(bodies('It works today. It ships tomorrow. Tell us!', 36)).toEqual([
			'It works today. It ships tomorrow.',
			'Tell us!'
		]);
	});
	it('does not leave a nearly empty post before a long paragraph', () => {
		expect(bodies('Hi.\n\nIt works today. It ships tomorrow.', 24)).toEqual([
			'Hi.\n\nIt works today.',
			'It ships tomorrow.'
		]);
	});
	it('cuts Chinese at its own full stops', () => {
		expect(bodies('今天上线了。明天继续改。谢谢大家。', 12)).toEqual([
			'今天上线了。明天继续改。',
			'谢谢大家。'
		]);
	});
	it('cuts between words, and inside a word only when nothing else is left', () => {
		expect(bodies('alpha beta gamma', 11)).toEqual(['alpha beta', 'gamma']);
		expect(bodies('abcdefghij', 4)).toEqual(['abcd', 'efgh', 'ij']);
	});
	it('keeps every part within the limit', () => {
		const text = 'We built it. '.repeat(60).trim();
		const parts = bodies(text, 100);
		expect(parts.length).toBeGreaterThan(7);
		expect(Math.max(...parts.map(letters))).toBeLessThanOrEqual(100);
		expect(parts.join(' ')).toBe(text);
	});
	it('keeps a link whole, even one longer than the limit', () => {
		const link = 'https://example.com/a.b?c=d&long=yes';
		expect(bodies(`See ${link} now`, 20)).toEqual(['See', link, 'now']);
	});
	it('moves a tracked link with its part, and only for accounts that share the text', () => {
		const url = 'https://example.com';
		const body = `Zuerst das Größte.\n\nMehr: ${url}`;
		const start = new TextEncoder().encode(body.slice(0, body.indexOf(url))).length;
		const link = (account_id: string) => ({
			account_id,
			link_id: 'l',
			url,
			short_url: 'https://s.example/1',
			start,
			end: start + url.length
		});
		const parts = splitText({ body }, 30, letters);
		const links = [link('shared'), link('own')];
		const follows = (id: string) => id === 'shared';
		expect(linksInPart(parts[0], links, follows)).toBeUndefined();
		expect(linksInPart(parts[1], links, follows)).toEqual([
			{ ...link('shared'), start: 6, end: 6 + url.length }
		]);
	});
	it('takes mentions along with their new place', () => {
		const target = { provider: 'bluesky' as const, kind: 'person' as const, id: 'did:1' };
		const body = 'Überblick heute.\n\nDanke an @anna.example!';
		const start = new TextEncoder().encode(body.slice(0, body.indexOf('@'))).length;
		const mentions = [{ start, end: start + 13, text: '@anna.example', target }];
		const parts = splitText({ body, mentions }, 26, letters);
		expect(parts.map((part) => part.body)).toEqual(['Überblick heute.', 'Danke an @anna.example!']);
		expect(parts[0].mentions).toEqual([]);
		expect(parts[1].mentions).toEqual([{ start: 9, end: 22, text: '@anna.example', target }]);
		expect(joinPostText(parts)).toEqual({ body, mentions });
	});
});

describe('threadSplitKey', () => {
	const posts = [
		{ key: 'p1', content: 'First', mediaIds: [] },
		{ key: 'p2', content: 'Second', mediaIds: [] }
	];
	const original = JSON.stringify({ draft: posts, variants: [], segmentSettingsByPost: {} });
	it('allows restoring an unchanged auto-split draft', () => {
		expect(threadSplitKey(posts, original)).toBe(threadSplitKey(posts, original));
	});
	it('does not consider account-specific edits unchanged', () => {
		const changed = JSON.stringify({
			draft: posts,
			variants: [['x', { p2: { content: 'Own second part', contentInherited: false } }]],
			segmentSettingsByPost: {}
		});
		expect(threadSplitKey(posts, changed)).not.toBe(threadSplitKey(posts, original));
	});
	it('keeps edited segment settings and replaced parts distinct', () => {
		const changed = JSON.stringify({
			draft: posts,
			variants: [],
			segmentSettingsByPost: { p2: { x: { reply_settings: 'mentionedUsers' } } }
		});
		expect(threadSplitKey(posts, changed)).not.toBe(threadSplitKey(posts, original));
		expect(threadSplitKey([{ ...posts[0], key: 'replacement' }, posts[1]], original)).not.toBe(
			threadSplitKey(posts, original)
		);
	});
});
