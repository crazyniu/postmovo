import { redirect } from '@sveltejs/kit';
import { resolveAppPath } from '#lib/app-path.ts';

// The query decides whether the address has moved, so it cannot be prerendered.
export const prerender = false;

/** Mentions were a tab of this page; notifications and saved views still say so. */
export const load = ({ url }: { url: URL }) => {
	if (url.searchParams.get('tab') !== 'mentions') return;
	const query = new URLSearchParams(url.search);
	query.delete('tab');
	redirect(308, resolveAppPath(`/community/mentions${query.size ? `?${query}` : ''}`));
};
