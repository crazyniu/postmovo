// PostMovo fork: where a post runs past its tightest character limit, so the
// composer can mark the extra text, as Buffer and X do.
import { platformTextLength, type PlatformLimit } from '#lib/platform-limits.ts';

const segmenter = new Intl.Segmenter(undefined, { granularity: 'grapheme' });

/**
 * The string offset after which `text` exceeds the tightest limit it breaks,
 * or undefined when it fits every limit. Cuts fall between graphemes.
 */
export function overLimitStart(text: string, limits: readonly PlatformLimit[]): number | undefined {
	const broken = limits
		.filter((limit) => platformTextLength(limit.key, text) > limit.limit)
		.toSorted((a, b) => a.limit - b.limit)[0];
	if (!broken) return undefined;
	const ends = [
		0,
		...Array.from(segmenter.segment(text), (part) => part.index + part.segment.length)
	];
	// The longest prefix that still fits; counting is monotonic in the prefix.
	let low = 0;
	let high = ends.length - 1;
	while (low < high) {
		const middle = Math.ceil((low + high) / 2);
		if (platformTextLength(broken.key, text.slice(0, ends[middle])) <= broken.limit) low = middle;
		else high = middle - 1;
	}
	return ends[low];
}

const overLimitClass = 'rounded-sm bg-destructive/15 text-destructive';

/** Highlights for the extra text, one per line: the editor draws a highlight only within a line. */
export function overLimitHighlights(text: string, limits: readonly PlatformLimit[]) {
	const start = overLimitStart(text, limits);
	if (start === undefined) return [];
	const ranges: { start: number; end: number; class: string }[] = [];
	let from = start;
	while (from < text.length) {
		const lineEnd = text.indexOf('\n', from);
		const end = lineEnd === -1 ? text.length : lineEnd;
		if (end > from) ranges.push({ start: from, end, class: overLimitClass });
		from = end + 1;
	}
	return ranges;
}
