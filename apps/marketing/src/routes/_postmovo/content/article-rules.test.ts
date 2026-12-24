// The rules of docs/development/postmovo-articles.md that a machine can check. The blog exists to
// bring sign-ups: an article that names the product late, or asks for nothing, fails here.
import { describe, expect, test } from 'vitest';
import { postmovoChannels, postmovoPostPlan } from '@openpost/social-images/postmovo-site';
import { planTotal, pricingValues } from '../pricing';
import { channelStatus } from './channel-status';
import { planFacts } from './plan-facts';

const files = import.meta.glob<string>('./blog/*.md', {
	query: '?raw',
	import: 'default',
	eager: true
});
const articles = Object.entries(files).map(([path, markdown]) => ({
	slug: path.replace(/^.*\/(.+)\.md$/u, '$1'),
	markdown
}));

// Link targets are not words a reader sees.
const visible = (markdown: string) => markdown.replace(/\]\([^)]*\)/gu, ']');
const words = (text: string) => text.split(/\s+/u).filter(Boolean).length;
const beforeQuestions = (markdown: string) =>
	visible(markdown.split(/^## Frequently asked questions$/mu)[0] ?? '');
const breaking = (rule: (markdown: string) => boolean) =>
	articles.filter(({ markdown }) => !rule(markdown)).map(({ slug }) => slug);

describe('what every blog article does for a sign-up', () => {
	test('there are articles to check', () => {
		expect(articles.length).toBe(postmovoPostPlan.length);
	});

	test('PostMovo appears in the first third, and at least three times before the questions', () => {
		expect(
			breaking((markdown) => {
				const text = beforeQuestions(markdown);
				const first = text.indexOf('PostMovo');
				return (
					first >= 0 &&
					words(text.slice(0, first)) <= words(text) * 0.34 &&
					text.split('PostMovo').length > 3
				);
			})
		).toEqual([]);
	});

	test('one link to the sign-up page stands alone in its paragraph, and nothing else asks', () => {
		expect(
			breaking((markdown) => {
				const alone =
					markdown.match(/^\[[^\]]+\]\(https:\/\/app\.postmovo\.com\/register\)$/gmu) ?? [];
				const every = markdown.match(/app\.postmovo\.com\/(?!mcp)/gu) ?? [];
				return alone.length === 1 && every.length === 1;
			})
		).toEqual([]);
	});

	test('the box under the article asks for something of its own', () => {
		const actions = postmovoPostPlan.map(({ slug, action }) => ({ slug, action: action ?? '' }));
		expect(
			actions.filter(({ action }) => action === '' || action.length > 60 || action.endsWith('.'))
		).toEqual([]);
	});

	test('the opening answers instead of announcing the article', () => {
		expect(
			breaking((markdown) => {
				const [opening = ''] = markdown.split('\n\n');
				return (
					words(visible(opening)) <= 75 &&
					!/\bthis (?:guide|article|post) (?:covers|shows|explains|walks|gives)\b/iu.test(opening)
				);
			})
		).toEqual([]);
	});

	test('no article writes out which network is closed: the sentence would go stale', () => {
		expect(
			breaking(
				(markdown) =>
					!/PostMovo[^.\n]*(?:cannot|can't|does not|is not|not open)[^.\n]*\byet\b|\bnot open (?:in PostMovo )?yet|\bopen today\b/iu.test(
						markdown
					)
			)
		).toEqual([]);
	});

	test('no picture of the app: the interface is not final', () => {
		expect(breaking((markdown) => !/^(?:!\[|PICTURE )/mu.test(markdown))).toEqual([]);
	});

	test('an article that leads to a network which has not opened says so with the status line', () => {
		const closed = postmovoChannels.filter((channel) => !channel.live).map(({ slug }) => slug);
		expect(
			breaking((markdown) => {
				const named = new Set(
					[...markdown.matchAll(/\{\{status:([^}]+)\}\}/gu)].flatMap(([, slugs]) =>
						slugs.split(',').map((slug) => slug.trim())
					)
				);
				return closed.every(
					(slug) => named.has(slug) || !markdown.includes(`](/channels/${slug})`)
				);
			})
		).toEqual([]);
	});
});

describe('the status line of a network', () => {
	const channels = [
		{ slug: 'one', name: 'One', live: true },
		{ slug: 'two', name: 'Two' },
		{ slug: 'three', name: 'Three' },
		{ slug: 'four', name: 'Four', live: true, draft: true }
	];

	test('is there only while something is missing', () => {
		const say = (slugs: string) => channelStatus(`{{status:${slugs}}}`, 'a.md', channels);
		expect(say('one')).toBe('');
		expect(say('one, two, three')).toBe(
			'Opening next in PostMovo: [Two](/channels/two) and [Three](/channels/three). [2 other networks](/channels) are open today.'
		);
		expect(say('four')).toBe(
			'For now, a post for [Four](/channels/four) arrives in your Four inbox at the planned time, and you tap **Post** there.'
		);
	});

	test('refuses a network that does not exist', () => {
		expect(() => channelStatus('{{status:five}}', 'a.md', channels)).toThrow(
			'a.md: no channel is called "five"'
		);
	});
});

describe('the plan facts of an article', () => {
	test('come from the plans', () => {
		const { trial, essentials, team } = pricingValues;
		expect(planFacts('{{trial}} days, then {{essentials}} or {{team}}', 'a.md')).toBe(
			`${trial} days, then ${essentials} or ${team}`
		);
		const shown = Number(planFacts('{{team-yearly}}', 'a.md').slice(1));
		expect(shown * 12).toBeCloseTo(planTotal('team', 'yearly'), 0);
	});

	test('leave the expressions of other tools alone', () => {
		const code = '{{ $json.title }} and {{ secrets.POSTMOVO_API_KEY }}';
		expect(planFacts(code, 'a.md')).toBe(code);
	});

	test('refuse a name nobody knows', () => {
		expect(() => planFacts('{{price}}', 'a.md')).toThrow('a.md: no plan fact is called "price"');
	});
});
