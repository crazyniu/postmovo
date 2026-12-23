// Article body blocks for the PostMovo blog and news pages, parsed from the Markdown files in
// `content/blog/` and `content/news/` by `markdown.ts`.
export interface Inline {
	text: string;
	href?: string;
	strong?: boolean;
	em?: boolean;
	code?: boolean;
}
export type Rich = readonly Inline[];

export type Block =
	| { h2: Rich }
	| { h3: Rich }
	| { p: Rich }
	| { ul: readonly Rich[] }
	| { ol: readonly Rich[] }
	| { code: string; lang?: string }
	| { quote: Rich }
	| { tip: Rich }
	| { image: string; alt: string }
	// The first cell of a row names it; `rows` leaves the header row out.
	| { table: { head: readonly Rich[]; rows: readonly (readonly Rich[])[] } };

export const richText = (rich: Rich) => rich.map((part) => part.text).join('');

// The anchor of a section heading, so a table of contents and search results can link to it.
export const headingId = (rich: Rich) =>
	richText(rich)
		.toLowerCase()
		.replace(/[^a-z0-9]+/gu, '-')
		.replace(/^-|-$/gu, '');
