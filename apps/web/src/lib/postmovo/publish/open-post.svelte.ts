// The post whose details are open. The address names it, so a reload, a link
// and the way back from another page find it open again.
import { createQuery } from '@tanstack/svelte-query';
import { publicationDetailQueryOptions } from '@openpost/query-catalog';
import { page } from '$app/state';
import { errorStatus } from '#lib/errors.ts';
import { queryAPI } from '#lib/query/api.ts';
import { queryClient } from '#lib/query/client.ts';
import { setAddress } from '../kit/address.ts';
import type { Publication } from './queue.ts';

interface Context {
	workspaceId: string;
	/** The app stands in the workspace the address is about. */
	ready: boolean;
	/** What the page has read already; the details follow it. */
	listed: readonly Publication[];
}

export function createOpenPost(context: () => Context) {
	const id = $derived(page.url.searchParams.get('open') ?? '');
	// The details keep their post while they slide away.
	let last = $state('');
	$effect(() => {
		if (id) last = id;
	});
	const shown = $derived(id || last);
	/** The post as it was where it was opened, until it is read. */
	let held = $state.raw<Publication | null>(null);
	const listed = $derived(shown ? context().listed.find((post) => post.id === shown) : undefined);
	const detail = createQuery(() => {
		const { workspaceId, ready } = context();
		return {
			...publicationDetailQueryOptions(queryAPI, workspaceId, shown),
			enabled: ready && workspaceId !== '' && id !== '' && !listed
		};
	});
	const publication = $derived(
		listed ?? detail.data ?? (held && held.id === shown ? held : null) ?? null
	);

	return {
		get id() {
			return id;
		},
		get open() {
			return id !== '' && context().ready;
		},
		get publication() {
			return publication;
		},
		/** Why there is nothing to show: the post is gone, or it could not be read. */
		get missing(): '' | 'gone' | 'failed' {
			if (publication || !detail.isError || detail.isFetching) return '';
			return errorStatus(detail.error) === 404 ? 'gone' : 'failed';
		},
		show(post: Publication) {
			held = post;
			void setAddress({ open: post.id });
		},
		/** Opens a post of which only the ID is known. */
		showID(postId: string) {
			void setAddress({ open: postId, q: '' });
		},
		async close() {
			if (id) await setAddress({ open: '' });
		},
		retry: () => void detail.refetch(),
		/** Something about the post changed; one that is not listed is read again. */
		refresh(post: Pick<Publication, 'id' | 'workspace_id'>) {
			const { queryKey } = publicationDetailQueryOptions(queryAPI, post.workspace_id, post.id);
			void queryClient.invalidateQueries({ queryKey, exact: true });
		}
	};
}
