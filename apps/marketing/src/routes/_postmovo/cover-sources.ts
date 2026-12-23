// Every article cover in two widths, so a card or a phone downloads the 640-pixel file and a
// wide or dense screen the 1280-pixel one. Paths are written out in full because the asset
// manifest check (scripts/asset-surfaces.mjs) finds assets by their literal references.
import { coverSrc } from './art';

const narrowCovers = {
	'blog-1': '/assets/marketing/postmovo/blog-1-640.webp',
	'blog-2': '/assets/marketing/postmovo/blog-2-640.webp',
	'blog-3': '/assets/marketing/postmovo/blog-3-640.webp',
	'blog-4': '/assets/marketing/postmovo/blog-4-640.webp',
	'blog-5': '/assets/marketing/postmovo/blog-5-640.webp',
	'blog-6': '/assets/marketing/postmovo/blog-6-640.webp',
	'blog-7': '/assets/marketing/postmovo/blog-7-640.webp',
	'blog-8': '/assets/marketing/postmovo/blog-8-640.webp',
	'blog-9': '/assets/marketing/postmovo/blog-9-640.webp',
	'blog-10': '/assets/marketing/postmovo/blog-10-640.webp',
	'blog-11': '/assets/marketing/postmovo/blog-11-640.webp',
	'blog-12': '/assets/marketing/postmovo/blog-12-640.webp',
	'blog-13': '/assets/marketing/postmovo/blog-13-640.webp',
	'blog-14': '/assets/marketing/postmovo/blog-14-640.webp',
	'blog-15': '/assets/marketing/postmovo/blog-15-640.webp',
	'blog-16': '/assets/marketing/postmovo/blog-16-640.webp',
	'blog-17': '/assets/marketing/postmovo/blog-17-640.webp',
	'blog-18': '/assets/marketing/postmovo/blog-18-640.webp',
	'blog-19': '/assets/marketing/postmovo/blog-19-640.webp',
	'blog-20': '/assets/marketing/postmovo/blog-20-640.webp',
	'blog-21': '/assets/marketing/postmovo/blog-21-640.webp',
	'blog-22': '/assets/marketing/postmovo/blog-22-640.webp',
	'blog-23': '/assets/marketing/postmovo/blog-23-640.webp',
	'blog-24': '/assets/marketing/postmovo/blog-24-640.webp',
	'blog-25': '/assets/marketing/postmovo/blog-25-640.webp',
	'blog-26': '/assets/marketing/postmovo/blog-26-640.webp',
	'blog-27': '/assets/marketing/postmovo/blog-27-640.webp',
	'blog-28': '/assets/marketing/postmovo/blog-28-640.webp',
	'blog-29': '/assets/marketing/postmovo/blog-29-640.webp',
	'blog-30': '/assets/marketing/postmovo/blog-30-640.webp',
	'blog-31': '/assets/marketing/postmovo/blog-31-640.webp',
	'blog-32': '/assets/marketing/postmovo/blog-32-640.webp',
	'blog-33': '/assets/marketing/postmovo/blog-33-640.webp',
	'blog-34': '/assets/marketing/postmovo/blog-34-640.webp',
	'blog-35': '/assets/marketing/postmovo/blog-35-640.webp',
	'blog-36': '/assets/marketing/postmovo/blog-36-640.webp',
	'blog-37': '/assets/marketing/postmovo/blog-37-640.webp',
	'blog-38': '/assets/marketing/postmovo/blog-38-640.webp',
	'blog-39': '/assets/marketing/postmovo/blog-39-640.webp',
	'blog-40': '/assets/marketing/postmovo/blog-40-640.webp',
	'blog-41': '/assets/marketing/postmovo/blog-41-640.webp',
	'blog-42': '/assets/marketing/postmovo/blog-42-640.webp',
	'news-1': '/assets/marketing/postmovo/news-1-640.webp',
	'news-2': '/assets/marketing/postmovo/news-2-640.webp',
	'news-3': '/assets/marketing/postmovo/news-3-640.webp',
	'news-4': '/assets/marketing/postmovo/news-4-640.webp',
	'news-5': '/assets/marketing/postmovo/news-5-640.webp',
	'news-6': '/assets/marketing/postmovo/news-6-640.webp'
} as const;

/** How wide a cover is drawn in a grid of post cards: three, two, then one to a row. */
export const cardCoverSizes = '(min-width: 1001px) 400px, (min-width: 641px) 46vw, 92vw';
/** How wide the cover beside an article's title is drawn; under 1000 pixels it fills the row. */
export const articleCoverSizes = '(min-width: 1001px) 608px, 94vw';

/** The `src` and `srcset` of a cover. An unknown cover gets the same stand-in `coverSrc` gives. */
export function coverSources(cover: string) {
	const src = coverSrc(cover);
	const narrow = Object.entries(narrowCovers).find(([key]) => src.endsWith(`/${key}.webp`))?.[1];
	return { src, srcset: narrow ? `${narrow} 640w, ${src} 1280w` : undefined };
}
