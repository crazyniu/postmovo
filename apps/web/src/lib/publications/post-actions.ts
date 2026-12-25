import { client } from '#lib/api/client.ts';
import type { components } from '#lib/api/types.js';
import { resolveAppPath } from '#lib/app-path.ts';
import { writeClipboardText } from '#lib/clipboard.ts';
import { publicationDraftCopy } from '#lib/composer/publication-client.ts';
import { unsentPart } from '#lib/delivery-presentation.ts';
import { toUserMessage } from '#lib/errors.ts';
import { m } from '#lib/paraglide/messages.js';
import { rememberRefusals } from '#lib/postmovo/composer/refusals.ts';
import { queryClient } from '#lib/query/client.ts';
import { ui } from '#lib/stores/ui.svelte.ts';
import { showToast } from '#lib/toast.ts';
import { openPostQueryKeys, seedPublicationDetail } from '@openpost/query-catalog';
import { publicationAppUrl, publicationProviderUrl } from './post-menu';

type Publication = components['schemas']['PublicationResponse'];

export type DuplicateOutcome =
	| { status: 'created'; draft: Publication }
	| { status: 'failed'; message: string }
	| { status: 'stale' };

/**
 * Creates a draft copy of a post and seeds the caches. The caller keeps `idempotencyKey`
 * across retries so an ambiguous response cannot create a second draft. `isCurrent` is checked
 * after the request; return false when the user or workspace changed meanwhile.
 */
export async function duplicatePublicationAsDraft(
	publication: Publication,
	options: {
		idempotencyKey: string;
		isCurrent?: () => boolean;
		failureMessage?: string;
	}
): Promise<DuplicateOutcome> {
	const workspaceId = publication.workspace_id;
	const isCurrent = options.isCurrent ?? (() => true);
	const fallback = options.failureMessage ?? m.publication_copy_failed();
	try {
		const { data, error } = await client.POST('/publications', {
			params: { header: { 'Idempotency-Key': options.idempotencyKey } },
			body: publicationDraftCopy(publication)
		});
		if (error || !data) {
			return { status: 'failed', message: toUserMessage(error, fallback) };
		}
		if (!isCurrent()) return { status: 'stale' };
		await Promise.all([
			queryClient.cancelQueries({
				queryKey: openPostQueryKeys.publications.detail(workspaceId, data.id),
				exact: true
			}),
			queryClient.cancelQueries({
				queryKey: openPostQueryKeys.publications.list(workspaceId)
			})
		]);
		if (!isCurrent()) return { status: 'stale' };
		seedPublicationDetail(queryClient, data, workspaceId);
		ui.invalidatePublications({ workspaceId, scopes: ['drafts', 'activity'] }, { immediate: true });
		return { status: 'created', draft: data };
	} catch {
		return { status: 'failed', message: fallback };
	}
}

/** A draft for the accounts that did not get the post, which knows why they refused it. */
export async function draftToMend(
	publication: Publication,
	renditionId: string,
	options: { idempotencyKey: string; isCurrent?: () => boolean }
): Promise<DuplicateOutcome> {
	const unsent = unsentPart(publication, renditionId);
	const outcome = await duplicatePublicationAsDraft(unsent, {
		...options,
		failureMessage: m.publication_edit_retry_failed()
	});
	if (outcome.status === 'created') rememberRefusals(outcome.draft.id, unsent);
	return outcome;
}

/** Copies the provider permalink for a published post, otherwise the post's app URL. */
export async function copyPublicationLink(
	publication: Pick<Publication, 'id' | 'status' | 'renditions'>
): Promise<void> {
	const url =
		publicationProviderUrl(publication) ??
		publicationAppUrl(
			window.location.origin,
			resolveAppPath(`/publications/${encodeURIComponent(publication.id)}`)
		);
	try {
		await writeClipboardText(url);
		showToast(m.publication_link_copied(), 'success');
	} catch {
		showToast(m.publication_link_copy_failed(), 'error');
	}
}
