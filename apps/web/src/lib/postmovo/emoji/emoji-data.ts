// PostMovo fork: emoji for the composer's picker, from emojibase (MIT). Each
// locale's names and keywords load on first use as their own chunk.

export interface Emoji {
	unicode: string;
	label: string;
	/** Lowercased label and keywords, for search. */
	terms: string;
	/** The five single-tone skins, light to dark, when the emoji has them. */
	skins?: readonly string[];
}

export interface EmojiGroup {
	key: string;
	label: string;
	emojis: readonly Emoji[];
}

interface CompactEmoji {
	unicode: string;
	label: string;
	group?: number;
	order?: number;
	tags?: string[];
	skins?: { unicode: string }[];
}

interface GroupMessage {
	key: string;
	message: string;
	order: number;
}

type Loader = () => Promise<[{ default: CompactEmoji[] }, { default: { groups: GroupMessage[] } }]>;

const loaders = {
	en: () =>
		Promise.all([
			import('emojibase-data/en/compact.json'),
			import('emojibase-data/en/messages.json')
		]),
	de: () =>
		Promise.all([
			import('emojibase-data/de/compact.json'),
			import('emojibase-data/de/messages.json')
		]),
	es: () =>
		Promise.all([
			import('emojibase-data/es/compact.json'),
			import('emojibase-data/es/messages.json')
		]),
	fr: () =>
		Promise.all([
			import('emojibase-data/fr/compact.json'),
			import('emojibase-data/fr/messages.json')
		]),
	it: () =>
		Promise.all([
			import('emojibase-data/it/compact.json'),
			import('emojibase-data/it/messages.json')
		]),
	ja: () =>
		Promise.all([
			import('emojibase-data/ja/compact.json'),
			import('emojibase-data/ja/messages.json')
		]),
	ko: () =>
		Promise.all([
			import('emojibase-data/ko/compact.json'),
			import('emojibase-data/ko/messages.json')
		]),
	pl: () =>
		Promise.all([
			import('emojibase-data/pl/compact.json'),
			import('emojibase-data/pl/messages.json')
		]),
	pt: () =>
		Promise.all([
			import('emojibase-data/pt/compact.json'),
			import('emojibase-data/pt/messages.json')
		]),
	ru: () =>
		Promise.all([
			import('emojibase-data/ru/compact.json'),
			import('emojibase-data/ru/messages.json')
		]),
	zh: () =>
		Promise.all([
			import('emojibase-data/zh/compact.json'),
			import('emojibase-data/zh/messages.json')
		]),
	'zh-hant': () =>
		Promise.all([
			import('emojibase-data/zh-hant/compact.json'),
			import('emojibase-data/zh-hant/messages.json')
		])
} satisfies Record<string, Loader>;

type EmojiLocale = keyof typeof loaders;

function isEmojiLocale(value: string): value is EmojiLocale {
	return Object.hasOwn(loaders, value);
}

// Group 2 holds skin tone and hair components, not emoji to post.
const COMPONENT_GROUP = 2;

/** The emojibase locale for an app locale: its language, else English. */
export function emojiLocale(appLocale: string): EmojiLocale {
	if (appLocale === 'zh-TW') return 'zh-hant';
	const language = appLocale.toLowerCase().split('-')[0] ?? 'en';
	return isEmojiLocale(language) ? language : 'en';
}

/** Groups the compact data in emojibase's order, without components. */
export function groupEmojis(data: readonly CompactEmoji[], groups: readonly GroupMessage[]) {
	const byGroup = new Map<number, Emoji[]>();
	const sorted = data
		.filter((item) => item.group !== undefined && item.group !== COMPONENT_GROUP)
		.toSorted((a, b) => (a.order ?? 0) - (b.order ?? 0));
	for (const item of sorted) {
		const list = byGroup.get(item.group!) ?? [];
		const skins = item.skins?.length === 5 ? item.skins.map((skin) => skin.unicode) : undefined;
		list.push({
			unicode: item.unicode,
			label: item.label,
			terms: [item.label, ...(item.tags ?? [])].join(' ').toLowerCase(),
			skins
		});
		byGroup.set(item.group!, list);
	}
	return groups
		.toSorted((a, b) => a.order - b.order)
		.filter((group) => byGroup.has(group.order))
		.map(
			(group): EmojiGroup => ({
				key: group.key,
				label: group.message.charAt(0).toLocaleUpperCase() + group.message.slice(1),
				emojis: byGroup.get(group.order)!
			})
		);
}

const cache = new Map<string, Promise<EmojiGroup[]>>();

export function loadEmojiGroups(appLocale: string): Promise<EmojiGroup[]> {
	const locale = emojiLocale(appLocale);
	let pending = cache.get(locale);
	if (!pending) {
		pending = loaders[locale]().then(([data, messages]) =>
			groupEmojis(data.default, messages.default.groups)
		);
		pending.catch(() => cache.delete(locale));
		cache.set(locale, pending);
	}
	return pending;
}

/**
 * Emoji whose name or a keyword starts with every word of the query. Exact
 * names come first, then names that start with the query, then names with
 * the words, then keyword matches; each in emojibase's order.
 */
export function searchEmojis(groups: readonly EmojiGroup[], query: string, limit = 90): Emoji[] {
	const phrase = query.trim().toLowerCase();
	const words = phrase.split(/\s+/).filter(Boolean);
	if (!words.length) return [];
	const ranked: { emoji: Emoji; rank: number }[] = [];
	for (const group of groups) {
		for (const emoji of group.emojis) {
			const terms = emoji.terms.split(' ');
			if (!words.every((word) => terms.some((term) => term.startsWith(word)))) continue;
			const label = emoji.label.toLowerCase();
			const labelWords = label.split(/[\s:-]+/);
			const rank =
				label === phrase
					? 0
					: label.startsWith(phrase)
						? 1
						: words.every((word) => labelWords.some((term) => term.startsWith(word)))
							? 2
							: 3;
			ranked.push({ emoji, rank });
		}
	}
	return ranked
		.toSorted((a, b) => a.rank - b.rank)
		.slice(0, limit)
		.map((entry) => entry.emoji);
}

/** 0 is the default yellow; 1–5 are light to dark. */
export function withSkin(emoji: Emoji, tone: number): string {
	return (tone > 0 && emoji.skins?.[tone - 1]) || emoji.unicode;
}

const RECENT_KEY = 'postmovo:emoji-recent';
const TONE_KEY = 'postmovo:emoji-tone';
const RECENT_LIMIT = 18;

// Stored one emoji per line: emoji never contain a line break.
export function readRecent(): string[] {
	return (localStorage.getItem(RECENT_KEY) ?? '')
		.split('\n')
		.filter(Boolean)
		.slice(0, RECENT_LIMIT);
}

export function rememberRecent(recent: readonly string[], unicode: string): string[] {
	const next = [unicode, ...recent.filter((item) => item !== unicode)].slice(0, RECENT_LIMIT);
	localStorage.setItem(RECENT_KEY, next.join('\n'));
	return next;
}

export function readTone(): number {
	const tone = Number(localStorage.getItem(TONE_KEY));
	return Number.isInteger(tone) && tone >= 0 && tone <= 5 ? tone : 0;
}

export function saveTone(tone: number) {
	localStorage.setItem(TONE_KEY, String(tone));
}
