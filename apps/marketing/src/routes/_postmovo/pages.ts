// The pages of a long list: the blog and each of its topics. The first page is the list's own
// address, the next ones are `<list>/page/<n>`.

/** Four rows of three. The blog's first page adds the newest post on top, as a wide card. */
export const cardsPerPage = 12;

export interface ListPages {
	/** The list's own address, which is also its first page. */
	path: string;
	current: number;
	total: number;
}

export const listPagePath = (path: string, page: number) =>
	page === 1 ? path : `${path}/page/${page}`;

export function listPage<T>(path: string, items: readonly T[], page: number) {
	const lead = path === '/blog' ? 1 : 0;
	const end = lead + page * cardsPerPage;
	const start = page === 1 ? 0 : end - cardsPerPage;
	const total = Math.max(1, Math.ceil((items.length - lead) / cardsPerPage));
	const pages: ListPages = { path, current: page, total };
	return { items: items.slice(start, end), start, pages };
}

/** The pages after the first, as the parameters a prerendered `[page]` route needs. */
export const laterPages = (path: string, items: readonly unknown[]) =>
	Array.from({ length: listPage(path, items, 1).pages.total - 1 }, (_, index) => String(index + 2));

/** Which page links to show: the ends, the current page and its neighbours; `null` is a gap. */
export function pageLinks(current: number, total: number): (number | null)[] {
	const shown = Array.from({ length: total }, (_, index) => index + 1).filter(
		(page) => page === 1 || page === total || Math.abs(page - current) <= 1
	);
	return shown.flatMap((page, index) => {
		const missing = index === 0 ? 0 : page - shown[index - 1] - 1;
		// A gap of one page is that page: dots would take the same room.
		return missing === 0 ? [page] : missing === 1 ? [page - 1, page] : [null, page];
	});
}
