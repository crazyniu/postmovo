import { redirect } from '@sveltejs/kit';
import { resolveAppPath } from '#lib/app-path.ts';
import { settingsOwnPage } from '#lib/settings-navigation.ts';

/**
 * URLs shaped like navigation labels (Posts, Ideas, Compose)
 * open the route that owns them, keeping the query (load functions cannot
 * read the hash).
 */
const routeAliases = {
	'/posts': '/publications',
	'/ideas': '/create',
	'/compose': '/'
} as const;

export function redirectAlias(alias: keyof typeof routeAliases, url: URL): never {
	redirect(308, resolveAppPath(`${routeAliases[alias]}${url.search}`));
}

/** An account's schedule opens beside the Queues list; its page of its own is gone. */
export function redirectChannel(id: string, url: URL): never {
	const query = new URLSearchParams(url.search);
	query.set('channel', id);
	redirect(308, resolveAppPath(`/queues?${query.toString()}`));
}

/**
 * PostMovo fork: a section that left Settings for a page of its own keeps its
 * old address, which mails, the CLI and bookmarks still use. The rest of the
 * query comes along, such as the result of a sign-in at a network.
 */
export function redirectOwnSettingsPage(url: URL): void {
	const target = settingsOwnPage(url.searchParams.get('tab'));
	if (!target) return;
	const query = new URLSearchParams(url.search);
	query.delete('tab');
	const search = query.toString();
	redirect(308, resolveAppPath(search ? `${target}?${search}` : target));
}
