// Cuts a long text into the posts of a thread: at an empty line where one is
// near enough, else at the end of a line, a sentence or a word.
import type { PostTextValue, TextMention } from '@openpost/platform-text/mentions';
import { composerURLs } from '#lib/components/compose/composer-links.ts';
import type { PostItem } from '#lib/components/compose/draft-utils.ts';
import type { ComposerTrackedLink } from '#lib/components/compose/tracked-links.ts';

export interface TextPart extends PostTextValue {
	/** Where the part starts in the whole text, in UTF-8 bytes. */
	start: number;
}

type Range = readonly [start: number, end: number];

const encoder = new TextEncoder();
const decoder = new TextDecoder();
const bytes = (text: string) => encoder.encode(text).length;

/** A post filled less than this waits for a finer cut. */
const FULL_ENOUGH = 0.4;

const matchEnds = (text: string, pattern: RegExp) =>
	[...text.matchAll(pattern)].map((match) => match.index + match[0].length);
const segmentStarts = (text: string, granularity: 'sentence' | 'word' | 'grapheme') =>
	[...new Intl.Segmenter(undefined, { granularity }).segment(text)].map(({ index }) => index);

/** Mentions and links, which no cut may tear apart. */
function wholeRanges(value: PostTextValue): Range[] {
	const raw = encoder.encode(value.body);
	const at = (offset: number) => decoder.decode(raw.subarray(0, offset)).length;
	return [
		...(value.mentions ?? []).map(({ start, end }): Range => [at(start), at(end)]),
		...composerURLs(value.body).map(({ start, end }): Range => [start, end])
	];
}

function partOf(value: PostTextValue, from: number, to: number): TextPart | undefined {
	const raw = value.body.slice(from, to);
	const body = raw.trim();
	if (!body) return undefined;
	const start = bytes(value.body.slice(0, from + raw.indexOf(body)));
	const end = start + bytes(body);
	const inside = (mention: TextMention) => mention.start >= start && mention.end <= end;
	return {
		start,
		body,
		...(value.mentions && {
			mentions: value.mentions
				.filter(inside)
				.map((mention) => ({ ...mention, start: mention.start - start, end: mention.end - start }))
		})
	};
}

/** Tracked links that went along with a part, at their place in it. */
export function linksInPart(
	part: TextPart,
	links: readonly ComposerTrackedLink[] | undefined,
	follows: (accountId: string) => boolean
): ComposerTrackedLink[] | undefined {
	const end = part.start + bytes(part.body);
	const inside = links
		?.filter((link) => follows(link.account_id) && link.start >= part.start && link.end <= end)
		.map((link) => ({ ...link, start: link.start - part.start, end: link.end - part.start }));
	return inside?.length ? inside : undefined;
}

/**
 * The parts of a text, each no longer than the limit by the network's own
 * counting. A single link or mention longer than the limit stays whole.
 */
export function splitText(
	value: PostTextValue,
	limit: number,
	count: (text: string) => number
): TextPart[] {
	const text = value.body;
	const whole = wholeRanges(value);
	const allowed = (cut: number) => !whole.some(([start, end]) => cut > start && cut < end);
	const levels = [
		matchEnds(text, /\n[^\S\n]*\n\s*/g),
		matchEnds(text, /\n+/g),
		segmentStarts(text, 'sentence'),
		segmentStarts(text, 'word'),
		segmentStarts(text, 'grapheme')
	].map((cuts) => cuts.filter(allowed));

	const parts: TextPart[] = [];
	const add = (from: number, to: number) => {
		const part = partOf(value, from, to);
		if (part) parts.push(part);
	};
	let from = 0;
	while (count(text.slice(from).trim()) > limit) {
		const length = (cut: number) => count(text.slice(from, cut).trim());
		const last = levels.map((cuts) => {
			let best: number | undefined;
			for (const cut of cuts) {
				if (cut <= from) continue;
				if (length(cut) > limit) break;
				best = cut;
			}
			return best;
		});
		const cut =
			last
				.slice(0, 3)
				.find((option) => option !== undefined && length(option) >= limit * FULL_ENOUGH) ??
			last.slice(2).find((option) => option !== undefined) ??
			levels[4].find((option) => option > from);
		if (cut === undefined) break;
		add(from, cut);
		from = cut;
	}
	add(from, text.length);
	return parts;
}

/** Only an untouched whole draft can be restored to the original single post. */
export function threadSplitKey(posts: readonly PostItem[], draftSnapshot: string): string {
	return JSON.stringify([posts.map(({ key }) => key), draftSnapshot]);
}
