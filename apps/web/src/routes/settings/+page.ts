import { redirectOwnSettingsPage } from '#lib/route-aliases.ts';

// The query decides whether the address has moved, so it cannot be prerendered.
export const prerender = false;

export const load = ({ url }: { url: URL }) => redirectOwnSettingsPage(url);
