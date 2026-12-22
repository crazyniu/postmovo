// PostMovo fork: the composer opens over the current page, as Buffer's Create
// post dialog. A shallow navigation gives the dialog its own URL (`/?…` for a
// new post, `/publications/<id>` to edit one) while the page underneath stays
// mounted; loading either URL directly still shows the full-page composer.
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
};

export type ComposerModalTarget = { kind: 'new' } | { kind: 'edit'; id: string };

const composerRoutes = new Set(['/', '/publications/[id]']);
const modalKey = Symbol('postmovo-composer-modal');

export function isComposerRoute(routeId: string | null | undefined): boolean {
	return composerRoutes.has(routeId ?? '');
}

// The dialog's target, or null when no composer is open over the page. The
// full-page composer routes keep their own shallow URLs to themselves.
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
	if (shallow.route.id === '/publications/[id]' && id) return { kind: 'edit', id };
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
