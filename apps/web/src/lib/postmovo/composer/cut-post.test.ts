import { describe, expect, it } from 'vitest';
import type { TextMention } from '@openpost/platform-text/mentions';
import type { PostItem, VariantPost } from '#lib/components/compose/draft-utils.ts';
import type { ComposerTrackedLink } from '#lib/components/compose/tracked-links.ts';
import { saysTheSame, writtenIn } from './cut-post.ts';

type Parts = Parameters<typeof writtenIn>[0];

const inherited = (content: string): VariantPost => ({
	content,
	mediaIds: [],
	contentInherited: true,
	mediaInherited: true
});
const first: PostItem = { key: 'one', content: 'The first half,', mediaIds: ['photo'] };
const second: PostItem = { key: 'two', content: 'and the second.', mediaIds: [] };
const mention: TextMention = {
	start: 4,
	end: 7,
	text: 'the',
	target: { provider: 'bluesky', kind: 'person', id: 'did:plc:someone' }
};
const trackedLink: ComposerTrackedLink = {
	account_id: 'x',
	link_id: 'link-1',
	url: 'https://a.example',
	short_url: 'https://s.example/1',
	start: 0,
	end: 3
};
/** One account follows the shared words, the other said all of its own in the first part. */
const cut: Parts = {
	posts: [first, second],
	variants: new Map([
		['x', { one: inherited(first.content), two: inherited(second.content) }],
		[
			'bluesky',
			{
				one: { ...inherited('In short'), contentInherited: false },
				two: { ...inherited(''), contentInherited: false }
			}
		]
	]),
	settings: { one: { x: { spoiler: 'no' } } },
	uploads: []
};
const mayGoBack = (now: Partial<Parts>) =>
	saysTheSame(writtenIn(cut), writtenIn({ ...cut, ...now }));
const forX = (one: Partial<VariantPost>, two: Partial<VariantPost> = {}): Partial<Parts> => ({
	variants: new Map(cut.variants).set('x', {
		one: { ...inherited(first.content), ...one },
		two: { ...inherited(second.content), ...two }
	})
});
const secondWith = (change: Partial<PostItem>): Partial<Parts> => ({
	posts: [first, { ...second, ...change }]
});

describe('a thread that goes back to one post', () => {
	it.each<[string, Partial<Parts>]>([
		['nothing changed', {}],
		['the saved parts have their identities', { posts: [{ ...first, id: '1' }, second] }],
		[
			'the editor hands back empty lists',
			secondWith({ mentions: { version: 1, spans: [] }, trackedLinks: [] })
		],
		['an account left', { variants: new Map([...cut.variants].slice(0, 1)) }],
		['the copy of the shared words is an old one', forX({ content: 'Before' })],
		[
			'the first part has a smaller picture for one account',
			forX({ mediaIds: ['small'], mediaInherited: false })
		],
		[
			'a setting of the first part changed',
			{ settings: { one: { x: { spoiler: 'yes' } }, two: { x: {} } } }
		],
		['a file is on its way to the first part', { uploads: ['one'] }]
	])('may when %s', (_what, now) => expect(mayGoBack(now)).toBe(true));

	it.each<[string, Partial<Parts>]>([
		[
			"an account's own words in the second part",
			forX({}, { content: 'Mine', contentInherited: false })
		],
		["an account's own words in the first part", forX({ contentInherited: false })],
		[
			"an account's own files in the second part",
			forX({}, { mediaIds: ['mine'], mediaInherited: false })
		],
		['words', secondWith({ content: 'and the end.' })],
		['a mention', secondWith({ mentions: { version: 1, spans: [mention] } })],
		['a tracked link', secondWith({ trackedLinks: [trackedLink] })],
		[
			'a link choice',
			secondWith({ link: { destinations: { x: { mode: 'custom', url: 'https://a.example' } } } })
		],
		[
			'a setting of the second part',
			{ settings: { ...cut.settings, two: { x: { spoiler: 'yes' } } } }
		],
		['a file on its way to the second part', { uploads: ['two'] }],
		['a part less', { posts: [first] }],
		['another order', { posts: [second, first] }]
	])('may not lose %s', (_what, now) => expect(mayGoBack(now)).toBe(false));
});
