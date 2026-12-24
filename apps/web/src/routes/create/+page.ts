import { redirect } from '@sveltejs/kit';
import { resolveAppPath } from '#lib/app-path.ts';

// The query decides whether the address has moved, so it cannot be prerendered.
export const prerender = false;

/** Templates and Feeds were tabs of this page; bookmarks and saved views still say so. */
export const load = ({ url }: { url: URL }) => {
	const tab = url.searchParams.get('tab');
	if (tab !== 'templates' && tab !== 'feeds') return;
	const query = new URLSearchParams(url.search);
	query.delete('tab');
	redirect(308, resolveAppPath(`/create/${tab}${query.size ? `?${query}` : ''}`));
};
