<script lang="ts">
	import DestructiveConfirmDialog from '#lib/components/destructive-confirm-dialog.svelte';
	import type { DestructiveActionOutcome } from '#lib/destructive-action-outcome.ts';
	import OverflowMenu from '#lib/components/overflow-menu.svelte';
	import ObjectMenuEntries, {
		type ObjectMenuEntry
	} from '#lib/components/object-menu-entries.svelte';
	import {
		copyPublicationLink,
		duplicatePublicationAsDraft
	} from '#lib/publications/post-actions.ts';
	import {
		publicationDeleteKind,
		publicationMenuEntries,
		publicationPartlyOut
	} from '#lib/publications/post-menu.ts';
	import { writeClipboardText } from '#lib/clipboard.ts';
	import { toUserMessage } from '#lib/errors.ts';
	import { buildDeliveryReport } from '#lib/delivery-report.ts';
	import { unsentPart } from '#lib/delivery-presentation.ts';
	import { socialAccountName } from '#lib/utils.ts';
	import { goto } from '$app/navigation';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { resolve } from '$app/paths';
	import { onDestroy } from 'svelte';
	import { loadPublicationDetail } from '#lib/api/performance-cache.ts';
	import { client } from '#lib/api/client.ts';
	import type { components } from '#lib/api/types.js';
	import { Button } from '@openpost/ui/components/button';
	import PageContainer from '#lib/components/page-container.svelte';
	import ComposerFrame from '#lib/postmovo/composer/composer-frame.svelte';
	import { followLinkWorkspace } from '#lib/postmovo/link-workspace.svelte.ts';
	import { reconnectAction, refreshSignedOut } from '#lib/postmovo/channels/reconnect.ts';
	import { refreshPublishViews } from '#lib/postmovo/publish/api.ts';
	import { followGoingOut } from '#lib/postmovo/publish/follow-going-out.svelte.ts';
	import PostRecord from '#lib/postmovo/publish/post-record.svelte';
	import VideoApproval from '#lib/postmovo/publish/video-approval.svelte';
	import { awaitsVideoApproval } from '#lib/postmovo/publish/post-views.ts';
	import ComposerLoading from '#lib/postmovo/composer/composer-loading.svelte';
	import { composerModal, composerPlace } from '#lib/postmovo/composer/composer-modal.ts';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import PublicationReviewControl from '#lib/components/publication-review-control.svelte';
	import PublicationReviewPreview from '#lib/components/publication-review-preview.svelte';
	import { createQuery } from '@tanstack/svelte-query';
	import { workspaceAccountsQueryOptions } from '@openpost/query-catalog';
	import { queryAPI } from '#lib/query/api.ts';
	import PublicationDeliveryCard from '#lib/components/publication-delivery-card.svelte';
	import PublicationResults from '#lib/tracked-links/publication-results.svelte';
	import PublicationHistory from '#lib/components/publication-history.svelte';
	import ComposeTextPost from '#lib/components/compose-text-post.svelte';
	import { createComposerPublicationClient } from '#lib/composer/publication-client.ts';
	import * as Sheet from '@openpost/ui/components/sheet';
	import { ui } from '#lib/stores/ui.svelte.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { timeLocale } from '#lib/postmovo/preferences/personal.svelte.ts';
	import { publishTimeZone } from '#lib/postmovo/publish/view-zone.svelte.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { isConfinedApprover } from '#lib/app-navigation.ts';
	import { auth, type AuthIdentityToken } from '#lib/stores/auth.ts';
	import { openPostQueryKeys } from '@openpost/query-catalog';
	import { publicationActivityOccurrence } from '#lib/publication-calendar.ts';
	import { queryClient } from '#lib/query/client.ts';
	import {
		loadPublicationForWorkspace,
		PublicationWorkspaceMismatchError
	} from './publication-load';
	import {
		PublicationOperationScope,
		type PublicationOperation
	} from '../publication-operation-scope';

	type Publication = components['schemas']['PublicationResponse'];
	let publication = $state.raw<Publication | null>(null);
	let hasLoaded = $state(false);
	let error = $state('');
	let requestedPublicationKey = $state('');
	let publicationRequestSequence = 0;
	let historyOpen = $state(false);
	let retryingRenditionID = $state('');
	let recoveryMessage = $state('');
	let recoveryFailed = $state(false);
	// A post that goes out again counts as planned until it is picked up, and a
	// planned post opens in the editor.
	let goesAgain = $state(false);
	let copying = $state(false);
	let removeDialogOpen = $state(false);
	let pendingRemoval = $state.raw<Publication | null>(null);
	let copyError = $state('');
	let copyRequest = { of: '', key: '' };
	let recoveryRequestSequence = 0;
	let copyRequestSequence = 0;
	const operationScope = new PublicationOperationScope<AuthIdentityToken | undefined>();

	// PostMovo fork: in the composer dialog the post comes from the dialog's URL.
	followLinkWorkspace();
	const place = composerPlace();
	const modal = composerModal();
	const publicationId = $derived(place.params.id ?? '');
	const initialWorkspaceId = $derived(place.url.searchParams.get('workspace_id'));
	const publicationWorkspaceId = $derived(
		initialWorkspaceId || workspaceCtx.currentWorkspace?.id || ''
	);
	const initialMediaIds = $derived(place.url.searchParams.getAll('media_id'));
	const initialAccountIds = $derived(
		(place.url.searchParams.get('account_ids') ?? '').split(',').filter(Boolean)
	);
	const readOnlyPublication = $derived(
		!workspaceCtx.currentWorkspace?.can_edit ||
			goesAgain ||
			publication?.status === 'published' ||
			publication?.status === 'publishing' ||
			publication?.status === 'failed' ||
			publication?.renditions?.some((rendition) => rendition.delivery !== undefined)
	);

	// PostMovo fork: a post that is going out shows the outcome by itself. One open
	// in the editor stays as it was opened.
	followGoingOut(
		() => (publication && readOnlyPublication ? [publication] : []),
		(stored) => {
			if (stored.id === publication?.id) {
				publication = stored;
				recoveryMessage = '';
			}
			refreshPublishViews(stored.workspace_id);
			refreshSignedOut(stored.workspace_id, stored.renditions ?? []);
		}
	);

	const accountsQuery = createQuery(() => ({
		...workspaceAccountsQueryOptions(queryAPI, publicationWorkspaceId),
		// A confined client cannot read the workspace's connected accounts.
		enabled: Boolean(publicationWorkspaceId) && !isConfinedApprover(workspaceCtx.currentWorkspace)
	}));
	const canEdit = $derived(Boolean(workspaceCtx.currentWorkspace?.can_edit));
	type Rendition = NonNullable<Publication['renditions']>[number];
	function renditionAccount(rendition: Rendition) {
		return accountsQuery.data?.find((account) => account.id === rendition.social_account_id);
	}
	function renditionLabel(rendition: Rendition) {
		const account = renditionAccount(rendition);

		return account ? socialAccountName(account) : undefined;
	}
	// Segments are canonical; the source text is only the fallback, so the same
	// words never appear twice.
	const postBlocks = $derived.by(() => {
		const segments = (publication?.segments ?? []).filter(
			(segment) => segment.body || segment.title
		);
		if (segments.length > 0)
			return segments.map((segment) => ({
				id: segment.id,
				title: segment.title,
				body: segment.body
			}));
		const source = publication?.source_text ?? '';
		return source ? [{ id: 'source', title: '', body: source }] : [];
	});

	const waitingVideos = $derived(
		canEdit ? (publication?.renditions ?? []).filter(awaitsVideoApproval) : []
	);

	// Reports exist only once something was delivered, and confined clients cannot read them.
	const resultsAvailable = $derived(
		!isConfinedApprover(workspaceCtx.currentWorkspace) &&
			Boolean(
				publication?.status === 'published' ||
				publication?.renditions?.some((rendition) => rendition.status === 'published')
			)
	);
	const hasPublishedLinks = $derived(
		[
			...postBlocks.map((block) => block.body),
			...(publication?.renditions ?? []).flatMap((rendition) => [
				rendition.body,
				...(rendition.segments ?? []).map((segment) => segment.body)
			])
		].some((text) => /https?:\/\//i.test(text))
	);

	async function copyDiagnosticReport() {
		const current = publication;
		if (!current) return;
		try {
			await writeClipboardText(
				buildDeliveryReport(
					{
						id: current.id,
						created_at: current.created_at,
						scheduled_at: current.scheduled_at,
						destinations: current.renditions ?? []
					},
					(rendition) => renditionLabel(rendition) ?? rendition.platform
				)
			);
			recoveryFailed = false;
			recoveryMessage = m.activity_report_copied();
		} catch {
			recoveryFailed = true;
			recoveryMessage = m.activity_report_copy_failed();
		}
	}
	type DetailOperation = PublicationOperation<AuthIdentityToken | undefined>;

	async function removeLocalRecord(): Promise<DestructiveActionOutcome> {
		const target = pendingRemoval;
		if (!target) return { ok: false };
		const operation = captureDetailOperation(target.id, target.workspace_id);
		await createComposerPublicationClient(target.workspace_id).delete(target.id, target.revision);
		if (!detailViewIsCurrent(operation)) return { ok: true };
		ui.invalidatePublications(
			{ workspaceId: target.workspace_id, scopes: ['activity', 'calendar', 'drafts'] },
			{ immediate: true }
		);
		await goto(resolve('publications'));
		return {
			ok: true,
			successMessage:
				publicationDeleteKind(target, true) === 'delete'
					? m.common_post_deleted()
					: m.publication_remove_success()
		};
	}

	function captureDetailOperation(id: string, workspaceId: string): DetailOperation {
		return operationScope.capture(auth.captureIdentity(), workspaceId, id);
	}

	function actorIsCurrent(operation: DetailOperation) {
		return operationScope.actorIsCurrent(operation, (identity) => auth.isIdentityCurrent(identity));
	}

	function detailViewIsCurrent(operation: DetailOperation) {
		return operationScope.viewIsCurrent(operation, {
			workspaceId: publicationWorkspaceId,
			viewKey: publicationId ?? '',
			isIdentityCurrent: (identity) => auth.isIdentityCurrent(identity)
		});
	}

	function recoveryViewIsCurrent(operation: DetailOperation, requestSequence: number) {
		return requestSequence === recoveryRequestSequence && detailViewIsCurrent(operation);
	}

	function copyViewIsCurrent(operation: DetailOperation, requestSequence: number) {
		return requestSequence === copyRequestSequence && detailViewIsCurrent(operation);
	}

	function invalidatePublicationActivity(workspaceId: string) {
		ui.invalidatePublications(
			{ workspaceId, scopes: ['activity'], activities: ['failed', 'scheduled'] },
			{ immediate: true }
		);
	}

	async function reconcilePublicationRecovery(operation: DetailOperation) {
		if (!actorIsCurrent(operation)) return false;
		const queryKey = openPostQueryKeys.publications.detail(
			operation.workspaceId,
			operation.viewKey
		);
		await queryClient.cancelQueries({ queryKey, exact: true });
		if (!actorIsCurrent(operation)) return false;
		await queryClient.invalidateQueries({ queryKey, exact: true, refetchType: 'none' });
		if (!actorIsCurrent(operation)) return false;
		invalidatePublicationActivity(operation.workspaceId);
		return true;
	}

	function formatDateTime(value: string) {
		return new Intl.DateTimeFormat(timeLocale(), {
			dateStyle: 'medium',
			timeStyle: 'short',
			timeZone: publishTimeZone()
		}).format(new Date(value));
	}

	async function loadPublication(id: string, workspaceId: string, force = false) {
		const requestSequence = ++publicationRequestSequence;
		const operation = captureDetailOperation(id, workspaceId);
		hasLoaded = false;
		error = '';
		try {
			if (!workspaceId) throw new Error(m.publication_edit_load_failed());
			const data = await loadPublicationForWorkspace(loadPublicationDetail, {
				publicationId: id,
				workspaceId,
				force,
				onWorkspaceMismatch: async () => {
					if (requestSequence === publicationRequestSequence && detailViewIsCurrent(operation)) {
						await goto(resolve('publications'));
					}
				}
			});
			if (requestSequence !== publicationRequestSequence || !detailViewIsCurrent(operation)) return;
			publication = data;
		} catch (err) {
			if (requestSequence !== publicationRequestSequence || !detailViewIsCurrent(operation)) return;
			error =
				err instanceof PublicationWorkspaceMismatchError
					? m.publication_edit_load_failed()
					: toUserMessage(err, m.publication_edit_load_failed());
			publication = null;
		} finally {
			if (requestSequence === publicationRequestSequence && detailViewIsCurrent(operation))
				hasLoaded = true;
		}
	}

	// PostMovo fork: back to Publish, or to the page under the dialog, unless the
	// author wants to write the next post.
	async function handleSuccess(createAnother = false) {
		// A window that closes refreshes the page behind it.
		if (createAnother || !modal) ui.triggerRefresh();
		if (createAnother && modal) modal.startOver();
		else if (createAnother && ui.startNewPost()) await goto(resolve('/'));
		else if (modal) modal.close();
		else await goto(resolve('publications'));
	}

	async function retryRendition(renditionID: string) {
		const currentPublication = publication;
		const rendition = currentPublication?.renditions?.find((item) => item.id === renditionID);
		if (!currentPublication || !rendition) return;
		const operation = captureDetailOperation(
			currentPublication.id,
			currentPublication.workspace_id
		);
		const requestSequence = ++recoveryRequestSequence;
		retryingRenditionID = renditionID;
		recoveryMessage = '';
		recoveryFailed = false;
		try {
			const { error: retryError } = await client.POST(
				'/publications/{id}/renditions/{account_id}/retry',
				{
					params: {
						path: { id: currentPublication.id, account_id: rendition.social_account_id },
						query: { target_key: rendition.target_key }
					}
				}
			);
			if (retryError) throw new Error(m.publication_delivery_retry_failed());
			if (!(await reconcilePublicationRecovery(operation))) return;
			if (!recoveryViewIsCurrent(operation, requestSequence)) return;
			recoveryMessage = m.publication_delivery_retry_queued();
			goesAgain = true;
			await loadPublication(currentPublication.id, currentPublication.workspace_id, true);
		} catch {
			if (recoveryViewIsCurrent(operation, requestSequence)) {
				recoveryFailed = true;
				recoveryMessage = m.publication_delivery_retry_failed();
			}
		} finally {
			if (recoveryViewIsCurrent(operation, requestSequence)) retryingRenditionID = '';
		}
	}

	async function reviewDestination(renditionID: string) {
		const accountID = publication?.renditions?.find(
			(rendition) => rendition.id === renditionID
		)?.social_account_id;
		await goto(
			resolve(
				// PostMovo fork: channels are fixed in Settings › Channels.
				accountID ? `/connections?account_id=${accountID}` : '/connections'
			)
		);
	}

	async function toggleFailureDismissal() {
		const currentPublication = publication;
		if (!currentPublication || currentPublication.status !== 'failed') return;
		const operation = captureDetailOperation(
			currentPublication.id,
			currentPublication.workspace_id
		);
		const requestSequence = ++recoveryRequestSequence;
		const wasDismissed = Boolean(currentPublication.failure_dismissed_at);
		retryingRenditionID = '';
		recoveryMessage = '';
		recoveryFailed = false;
		try {
			const response = wasDismissed
				? await client.DELETE('/publications/{id}/failure-dismissal', {
						params: { path: { id: currentPublication.id } }
					})
				: await client.POST('/publications/{id}/failure-dismissal', {
						params: { path: { id: currentPublication.id } }
					});
			if (response.error) throw new Error(m.activity_dismiss_failed_error());
			if (!(await reconcilePublicationRecovery(operation))) return;
			if (!recoveryViewIsCurrent(operation, requestSequence)) return;
			recoveryMessage = wasDismissed ? m.common_undo() : m.activity_dismissed_failed();
			await loadPublication(currentPublication.id, currentPublication.workspace_id, true);
		} catch {
			if (recoveryViewIsCurrent(operation, requestSequence)) {
				recoveryFailed = true;
				recoveryMessage = m.activity_dismiss_failed_error();
			}
		}
	}

	/** Copies the whole post, or what is left to send when `failedID` names a failed channel. */
	async function copyAsDraft(failedID = '') {
		const currentPublication = publication;
		if (!currentPublication || copying) return;
		const operation = captureDetailOperation(
			currentPublication.id,
			currentPublication.workspace_id
		);
		const requestSequence = ++copyRequestSequence;
		copying = true;
		copyError = '';
		// Reuse this key after an ambiguous response so a retry cannot create a second draft.
		if (!copyRequest.key || copyRequest.of !== failedID)
			copyRequest = { of: failedID, key: crypto.randomUUID() };
		try {
			const outcome = await duplicatePublicationAsDraft(
				failedID ? unsentPart(currentPublication, failedID) : currentPublication,
				{ idempotencyKey: copyRequest.key, isCurrent: () => actorIsCurrent(operation) }
			);
			if (outcome.status === 'failed') {
				if (copyViewIsCurrent(operation, requestSequence)) copyError = outcome.message;
				return;
			}
			if (outcome.status === 'stale' || !copyViewIsCurrent(operation, requestSequence)) return;
			await goto(resolve(`publications/${outcome.draft.id}`));
		} finally {
			if (copyViewIsCurrent(operation, requestSequence)) copying = false;
		}
	}

	const removalKind = $derived(
		pendingRemoval ? publicationDeleteKind(pendingRemoval, canEdit) : null
	);
	const menuEntries = $derived.by((): ObjectMenuEntry[] => {
		const current = publication;
		if (!current) return [];
		const extra: ObjectMenuEntry[] = [];
		if (current.status === 'failed') {
			extra.push(
				{
					kind: 'item',
					id: 'copy-report',
					label: m.activity_copy_report(),
					icon: 'copy',
					run: () => void copyDiagnosticReport()
				},
				{
					kind: 'item',
					id: 'toggle-dismissal',
					label: current.failure_dismissed_at ? m.common_undo() : m.common_dismiss(),
					icon: current.failure_dismissed_at ? 'refresh' : 'eye-off',
					run: () => void toggleFailureDismissal()
				}
			);
		}
		return publicationMenuEntries(current, {
			canEdit,
			onDuplicate: () => void copyAsDraft(),
			duplicating: copying,
			onCopyLink: () => void copyPublicationLink(current),
			onDelete: () => {
				pendingRemoval = current;
				removeDialogOpen = true;
			},
			extra
		});
	});

	$effect(() => {
		const requestKey = `${publicationWorkspaceId}:${publicationId}`;
		if (publicationId && publicationWorkspaceId && requestKey !== requestedPublicationKey) {
			operationScope.supersedeView();
			recoveryRequestSequence += 1;
			copyRequestSequence += 1;
			retryingRenditionID = '';
			recoveryMessage = '';
			recoveryFailed = false;
			goesAgain = false;
			copying = false;
			copyError = '';
			copyRequest = { of: '', key: '' };
			requestedPublicationKey = requestKey;
			loadPublication(publicationId, publicationWorkspaceId);
		}
	});

	onDestroy(() => {
		publicationRequestSequence += 1;
		recoveryRequestSequence += 1;
		copyRequestSequence += 1;
		operationScope.destroy();
	});
</script>

<svelte:head>
	<title
		>{publication
			? readOnlyPublication
				? m.publication_detail_title()
				: m.publication_edit_title()
			: m.publication_edit_loading_title()} - {m.common_openpost()}</title
	>
</svelte:head>

{#snippet videoApprovals(post: Publication)}
	{#each waitingVideos as rendition (rendition.id)}
		<VideoApproval publication={post} {rendition} />
	{/each}
{/snippet}
{#snippet recordPreview()}
	{#if publication}
		<PublicationReviewPreview
			{publication}
			accounts={accountsQuery.data ?? []}
			settingsDisclosure
		/>
	{/if}
{/snippet}
{#snippet recordResults()}
	{#if publication}
		{#key publication.id}
			<PublicationResults
				workspaceId={publication.workspace_id}
				publicationId={publication.id}
				hasLinks={hasPublishedLinks}
				accountLabel={(accountId) => {
					const rendition = publication?.renditions?.find(
						(item) => item.social_account_id === accountId
					);
					return rendition && renditionLabel(rendition);
				}}
				onreuse={canEdit ? () => void copyAsDraft() : undefined}
				reusing={copying}
			/>
		{/key}
	{/if}
{/snippet}

{#if modal && !hasLoaded}
	<ComposerLoading />
{:else if !hasLoaded || (error && !publication) || (publication && readOnlyPublication)}
	<PageContainer
		title={!hasLoaded ? m.publication_edit_loading_title() : m.publication_detail_title()}
		loading={!hasLoaded}
		loadingLayout="composer"
		loadingMessage={m.publication_edit_loading_title()}
	>
		{#snippet actions()}
			<Button variant="ghost" href={resolve('publications')} class="gap-1.5">
				<ThemeIcon role="arrow-left" class="size-4" />
				{m.common_posts()}
			</Button>
			{#if publication}
				<OverflowMenu label={m.day_posts_actions()}>
					{#snippet items()}
						<ObjectMenuEntries kind="dropdown" entries={menuEntries} />
					{/snippet}
				</OverflowMenu>
			{/if}
		{/snippet}

		{#if error && !publication}
			<InlineNotice tone="error" message={error}>
				{#snippet actions()}
					<Button
						onclick={() =>
							publicationId &&
							publicationWorkspaceId &&
							loadPublication(publicationId, publicationWorkspaceId)}
					>
						{m.common_retry()}
					</Button>
					<Button variant="outline" onclick={() => goto(resolve('/'))}>
						{m.common_back()}
					</Button>
				{/snippet}
			</InlineNotice>
		{:else if publication}
			<!-- PostMovo fork: the record in PostMovo's layout; the pieces and their
				 actions stay upstream's. -->
			<PostRecord
				{publication}
				when={formatDateTime(publicationActivityOccurrence(publication))}
				blocks={postBlocks}
				showNumbers={resultsAvailable}
				canRefresh={canEdit}
				preview={!canEdit || (accountsQuery.data?.length ?? 0) > 0 ? recordPreview : undefined}
				results={resultsAvailable ? recordResults : undefined}
			>
				{#snippet notices()}
					<PublicationReviewControl
						workspaceId={publication!.workspace_id}
						publicationId={publication!.id}
						reviewState={publication!.review_state ?? ''}
						onChanged={(next) => {
							publication = next;
						}}
					/>
					{#if recoveryMessage}
						<InlineNotice tone={recoveryFailed ? 'error' : 'info'} message={recoveryMessage} />
					{/if}
					{#if copyError}
						<InlineNotice tone="error" message={copyError} />
					{/if}
					{@render videoApprovals(publication!)}
				{/snippet}
				{#snippet channel(rendition)}
					<!-- The reconcile time is operator detail. -->
					<PublicationDeliveryCard
						rendition={{
							...rendition,
							delivery: rendition.delivery && {
								...rendition.delivery,
								last_reconciled_at: undefined
							}
						}}
						variant="compact"
						destinationLabel={renditionLabel(rendition)}
						accountAvatarUrl={renditionAccount(rendition)?.account_avatar_url}
						retrying={retryingRenditionID === rendition.id}
						onRetry={canEdit ? retryRendition : undefined}
						onEdit={canEdit ? copyAsDraft : undefined}
						onReconnect={reconnectAction(renditionAccount(rendition))}
						onManualResolution={canEdit ? reviewDestination : undefined}
					/>
				{/snippet}
				{#snippet history()}
					<PublicationHistory
						publicationId={publication!.id}
						workspaceId={publication!.workspace_id}
						showHeading={false}
						onManualResolution={workspaceCtx.currentWorkspace?.can_edit
							? reviewDestination
							: undefined}
					/>
				{/snippet}
			</PostRecord>
		{/if}
	</PageContainer>
{:else if publication}
	<ComposerFrame title={m.publication_edit_title()}>
		<div class="flex min-h-0 flex-1 flex-col overflow-hidden">
			{#if copyError}
				<div class="shrink-0 px-3 pt-2 sm:px-4">
					<InlineNotice tone="error" message={copyError} />
				</div>
			{/if}
			{#if waitingVideos.length > 0}
				<div class="shrink-0 px-3 pt-2 sm:px-4">{@render videoApprovals(publication)}</div>
			{/if}
			<ComposeTextPost
				initialPublication={publication}
				{initialWorkspaceId}
				{initialAccountIds}
				{initialMediaIds}
				onSuccess={(createAnother) => void handleSuccess(createAnother)}
				onDeleted={() => void handleSuccess()}
				onOpenVersionHistory={() => (historyOpen = true)}
				onCopyAsDraft={publication.status === 'scheduled' ? () => void copyAsDraft() : undefined}
				copyingDraft={copying}
			/>
			<Sheet.Root bind:open={historyOpen}>
				<Sheet.Content
					side="right"
					class="w-full! gap-0 overflow-hidden p-0 sm:max-w-lg!"
					data-testid="publication-history-drawer"
				>
					<Sheet.Header class="shrink-0 border-b px-4 py-3 pe-14 text-start">
						<Sheet.Title>{m.common_version_history()}</Sheet.Title>
					</Sheet.Header>
					<div
						class="min-h-0 flex-1 overflow-y-auto px-4 py-4"
						data-testid="publication-history-scroll"
					>
						<PublicationHistory
							publicationId={publication.id}
							workspaceId={publication.workspace_id}
							headingLevel={3}
							showHeading={false}
							onManualResolution={workspaceCtx.currentWorkspace?.can_edit
								? reviewDestination
								: undefined}
						/>
					</div>
				</Sheet.Content>
			</Sheet.Root>
		</div>
	</ComposerFrame>
{/if}

<DestructiveConfirmDialog
	bind:open={removeDialogOpen}
	title={removalKind === 'delete' ? m.day_posts_delete_confirm() : m.common_remove_from_openpost()}
	description={removalKind === 'delete'
		? pendingRemoval && publicationPartlyOut(pendingRemoval)
			? m.postmovo_posts_delete_partly_out()
			: m.day_posts_delete_body()
		: m.publication_remove_description()}
	confirmLabel={removalKind === 'delete' ? undefined : m.common_remove_from_openpost()}
	onConfirm={removeLocalRecord}
/>
