// PostMovo fork: how a network's mark sits on its colour tile. The official marks fill their
// frame differently, and several are thin lines that fade out in a badge of 14 to 24 pixels.
// The app's tiles and the public site's share these values, so a network looks the same on both.
import { getPlatformKey } from '#lib/utils.ts';

export interface MarkFit {
	/** The mark's share of the tile's side. */
	scale: number;
	/** Extra line width in the mark's own units, a 24th of its frame. */
	line: number;
}

const usual: MarkFit = { scale: 0.62, line: 0 };
const fits = new Map<string, MarkFit>([
	['threads', { scale: 0.72, line: 0.9 }],
	['x', { scale: 0.6, line: 0.7 }],
	['instagram', { scale: 0.68, line: 0.5 }],
	['facebook', { scale: 0.68, line: 0 }],
	['youtube', { scale: 0.72, line: 0 }],
	['pinterest', { scale: 0.7, line: 0 }],
	['bluesky', { scale: 0.68, line: 0 }],
	['mastodon', { scale: 0.66, line: 0 }],
	['discord', { scale: 0.7, line: 0 }],
	['telegram', { scale: 0.66, line: 0 }],
	['slack', { scale: 0.6, line: 0 }],
	['wordpress', { scale: 0.76, line: 0.25 }],
	['devto', { scale: 0.8, line: 0 }],
	['nostr', { scale: 0.66, line: 0 }],
	['kick', { scale: 0.58, line: 0 }],
	['dribbble', { scale: 0.72, line: 0.5 }],
	['whop', { scale: 0.7, line: 0 }],
	['pixelfed', { scale: 0.68, line: 0 }],
	['lemmy', { scale: 0.82, line: 0.8 }],
	['piefed', { scale: 0.66, line: 0 }]
]);

/** From this many pixels a mark's own lines are wide enough; it keeps a trace of the extra. */
const largeMark = 24;

/** The fit of a network's mark; `size` is the mark's own side in pixels. */
export function markFit(platform: string, size = 0): MarkFit {
	const fit = fits.get(getPlatformKey(platform)) ?? usual;
	return size < largeMark ? fit : { ...fit, line: fit.line * 0.4 };
}

const blackBrands = new Set(['x', 'threads', 'tiktok', 'devto']);

/** Networks whose colour is black: on a dark page their tile turns white with a black mark. */
export const isBlackBrand = (platform: string) => blackBrands.has(getPlatformKey(platform));

const colouredMarks = new Set(['slack']);

/** Networks whose official mark brings its own colours: on a tile it is drawn in white. */
export const isColouredMark = (platform: string) => colouredMarks.has(getPlatformKey(platform));
