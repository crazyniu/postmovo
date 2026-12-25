// PostMovo fork: the composer opens over the current page, as Buffer's Create
// post dialog. A shallow navigation gives the dialog its own URL (`/?…` for a
// new post, `/publications/<id>` to edit one) while the page underneath stays
// mounted. Loading `/?…` directly opens the dialog over the landing page;
// loading an edit's URL shows the full-page composer.
import { getContext, setContext } from 'svelte';
import { goto } from '$app/navigation';
import { page } from '$app/state';

type Place = {
	readonly url: typeof page.url;
	readonly params: Readonly<Record<string, string | undefined>>;
};

export type ComposerModal = Place & {
	close(): void;
	/** Replaces the finished post with an empty one in the same dialog. */
	startOver(): void;
	/** Replaces the finished post with a stored one in the same dialog. */
	openPost(id: string): void;
	/** The browser's Back button asks no navigation guard: whether the post holds work it would drop. */
	guardBack(holdsWork: () => boolean): void;
};

export type ComposerModalTarget = { kind: 'new' } | { kind: 'edit'; id: string };

const editRoute = '/publications/[id]';
const modalKey = Symbol('postmovo-composer-modal');

// The page that shows the composer itself, without the dialog.
export function isComposerRoute(routeId: string | null | undefined): boolean {
	return routeId === editRoute;
}

// Whether a new post's address says anything about it: its time, channel,
// files or a draft handed over by another page.
export function describesPost(params: Pick<URLSearchParams, 'has'>): boolean {
	return ['date', 'account_ids', 'media_id', 'tool_draft'].some((name) => params.has(name));
}

// The dialog's target, or null when no composer is open over the page. The
// full-page composer keeps its own shallow URLs to itself.
export function composerModalTarget(
	routeId: string | null | undefined,
	shallow: {
		route: { id: string } | null;
		params: Readonly<Record<string, string | undefined>> | null;
	} | null
): ComposerModalTarget | null {
	if (isComposerRoute(routeId) || !shallow?.route) return null;
	if (shallow.route.id === '/') return { kind: 'new' };
	const id = shallow.params?.id;
	if (shallow.route.id === editRoute && id) return { kind: 'edit', id };
	return null;
}

// Opens a new post (`/?…`) or a queued or draft post's edit page in the
// composer dialog over the current page.
export function openComposerDialog(href: string): Promise<void> {
	return goto(href, { shallow: true });
}

export function provideComposerModal(modal: ComposerModal): void {
	setContext(modalKey, modal);
}

export function composerModal(): ComposerModal | undefined {
	return getContext<ComposerModal | undefined>(modalKey);
}

// Where the composer is: the dialog's URL when it is open over a page,
// otherwise the page's own. Call during component initialisation.
export function composerPlace(): Place {
	const modal = composerModal();
	return {
		get url() {
			return modal ? modal.url : page.url;
		},
		get params() {
			return modal ? modal.params : page.params;
		}
	};
}
