import { describe, expect, it } from 'vitest';
import { emojiLocale, groupEmojis, searchEmojis, withSkin } from './emoji-data.ts';

const groups = [
	{ key: 'smileys-emotion', message: 'smileys & emotion', order: 0 },
	{ key: 'people-body', message: 'people & body', order: 1 },
	{ key: 'component', message: 'components', order: 2 },
	{ key: 'flags', message: 'flags', order: 9 }
];
const tones = ['👋🏻', '👋🏼', '👋🏽', '👋🏾', '👋🏿'];
const data = [
	{
		unicode: '👋',
		label: 'waving hand',
		group: 1,
		order: 190,
		tags: ['hand', 'wave'],
		skins: tones.map((unicode) => ({ unicode }))
	},
	{ unicode: '😂', label: 'face with tears of joy', group: 0, order: 3, tags: ['laugh', 'tears'] },
	{ unicode: '😀', label: 'grinning face', group: 0, order: 1, tags: ['face', 'grin'] },
	{ unicode: '🏻', label: 'light skin tone', group: 2, order: 400 },
	{ unicode: '🇦', label: 'regional indicator A' }
];

describe('emoji data', () => {
	it('groups emoji in order and leaves out components and ungrouped symbols', () => {
		const grouped = groupEmojis(data, groups);
		expect(
			grouped.map((group) => [group.label, group.emojis.map((emoji) => emoji.unicode)])
		).toEqual([
			['Smileys & emotion', ['😀', '😂']],
			['People & body', ['👋']]
		]);
	});

	it('finds emoji whose name or keywords start with every searched word', () => {
		const grouped = groupEmojis(data, groups);
		expect(searchEmojis(grouped, 'laugh').map((emoji) => emoji.unicode)).toEqual(['😂']);
		expect(searchEmojis(grouped, 'FACE gri').map((emoji) => emoji.unicode)).toEqual(['😀']);
		expect(searchEmojis(grouped, 'ace')).toEqual([]);
		expect(searchEmojis(grouped, '  ')).toEqual([]);
	});

	it('puts the emoji named by the search first', () => {
		const grouped = groupEmojis(
			[
				{ unicode: '❤️‍🔥', label: 'heart on fire', group: 0, order: 1, tags: ['fire', 'love'] },
				{ unicode: '🧯', label: 'fire extinguisher', group: 0, order: 2, tags: ['extinguish'] },
				{ unicode: '🔥', label: 'fire', group: 0, order: 3, tags: ['flame', 'hot'] },
				{ unicode: '🚒', label: 'fire engine', group: 0, order: 4, tags: ['engine', 'truck'] }
			],
			groups
		);
		expect(searchEmojis(grouped, 'fire').map((emoji) => emoji.unicode)).toEqual([
			'🔥',
			'🧯',
			'🚒',
			'❤️‍🔥'
		]);
	});

	it('uses the chosen skin tone only where an emoji has one', () => {
		const [smileys, people] = groupEmojis(data, groups);
		expect(withSkin(people!.emojis[0]!, 3)).toBe('👋🏽');
		expect(withSkin(people!.emojis[0]!, 0)).toBe('👋');
		expect(withSkin(smileys!.emojis[0]!, 3)).toBe('😀');
	});

	it('names emoji in the app language when emojibase has it', () => {
		expect(emojiLocale('zh')).toBe('zh');
		expect(emojiLocale('zh-TW')).toBe('zh-hant');
		expect(emojiLocale('pt-BR')).toBe('pt');
		expect(emojiLocale('ar')).toBe('en');
	});
});
