<script lang="ts">
	import { apiProblem, toUserMessage } from '#lib/errors.ts';
	import { onDestroy } from 'svelte';
	import { createQuery } from '@tanstack/svelte-query';
	import {
		publicationReviewsQueryOptions,
		publicationReviewKeys,
		workspaceTeamQueryOptions,
		workspaceAccountsQueryOptions,
		type Publication,
		type PublicationReview
	} from '@openpost/query-catalog';
	import { publicationReviewQueryAPI } from '#lib/query/publication-reviews.ts';
	import Disclosure from '#lib/components/disclosure.svelte';
	import { workspaceSettingsQueryAPI } from '#lib/query/workspace-settings.ts';
	import { queryAPI } from '#lib/query/api.ts';
	import { queryClient } from '#lib/query/client.ts';
	import {
		captureQueryMutationSession,
		queryMutationSessionIsCurrent
	} from '#lib/query/authorization-boundary.ts';
	import { client } from '#lib/api/client.ts';
	import { auth } from '#lib/stores/auth.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { ui } from '#lib/stores/ui.svelte.ts';
	import { showToast } from '#lib/toast.ts';
	import { approveLabel, approvedWords } from '#lib/postmovo/publish/approved-send.ts';
	import { approversFor } from '#lib/postmovo/team/approvers.ts';
	import * as Dialog from '@openpost/ui/components/dialog';
	import { Button } from '@openpost/ui/components/button';
	import { Textarea } from '@openpost/ui/components/textarea';
	import AppSelect from './app-select.svelte';
	import InlineNotice from './inline-notice.svelte';
	import PublicationReviewPreview from './publication-review-preview.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { dotted } from '#lib/i18n.ts';
	let {
		workspaceId,
		publicationId = '',
		reviewState = '',
		prepare,
		onChanged,
		openRequest = $bindable(false),
		trigger = true
	}: {
		workspaceId: string;
		publicationId?: string;
		reviewState?: string;
		prepare?: () => Promise<Publication>;
		onChanged: (post: Publication) => void | Promise<void>;
		/** Set to true to open the review dialog; the control resets it once handled. */
		openRequest?: boolean;
		/** PostMovo fork: the composer opens the dialog from its own controls. */
		trigger?: boolean;
	} = $props();
	let open = $state(false),
		busy = $state(false),
		error = $state(''),
		held = $state(''),
		reviewerId = $state(''),
		note = $state(''),
		feedback = $state('');
	let post = $state.raw<Publication>();
	const team = createQuery(() => workspaceTeamQueryOptions(workspaceSettingsQueryAPI, workspaceId));
	const accounts = createQuery(() => ({
		...workspaceAccountsQueryOptions(queryAPI, workspaceId),
		enabled: open
	}));
	const reviews = createQuery(() => ({
		...publicationReviewsQueryOptions(
			publicationReviewQueryAPI,
			workspaceId,
			post?.id ?? publicationId
		),
		enabled: open && Boolean(post?.id ?? publicationId)
	}));
	const clients = $derived(approversFor(team.data?.members, $auth.user?.id));
	const canEdit = $derived(
		Boolean(
			workspaceCtx.currentWorkspace?.id === workspaceId && workspaceCtx.currentWorkspace.can_edit
		)
	);
	$effect(() => {
		if (open && !reviewerId && clients.length === 1) reviewerId = clients[0].user_id;
	});
	const latest = $derived(reviews.data?.[0]);
	const canDecide = $derived(
		latest?.current &&
			!latest.decision &&
			latest.reviewer_id === $auth.user?.id &&
			post?.review_state === 'pending'
	);
	const canSend = $derived(
		!canDecide &&
			canEdit &&
			clients.length > 0 &&
			Boolean(workspaceCtx.currentWorkspace?.client_reviews_enabled) &&
			post?.status === 'draft'
	);
	function memberName(member: (typeof clients)[number]) {
		return member.display_name?.trim() || member.email;
	}
	let destroyed = false;
	onDestroy(() => {
		destroyed = true;
	});
	function scope() {
		const session = captureQueryMutationSession(),
			workspace = workspaceId,
			id = publicationId;
		return () =>
			!destroyed &&
			workspace === workspaceId &&
			(!id || id === publicationId) &&
			queryMutationSessionIsCurrent(session);
	}
	async function show() {
		const current = scope();
		busy = true;
		error = '';
		held = '';
		open = true;
		try {
			const next = prepare
				? await prepare()
				: await queryAPI.getPublication(workspaceId, publicationId, new AbortController().signal);
			if (current()) post = next;
		} catch (cause) {
			if (current()) error = toUserMessage(cause, m.review_failed());
		} finally {
			if (current()) busy = false;
		}
	}
	async function reconcile(id: string, current: () => boolean) {
		const next = await queryAPI.getPublication(workspaceId, id, new AbortController().signal);
		if (!current()) return;
		post = next;
		await onChanged(next);
		ui.invalidatePublications(
			{ workspaceId, scopes: ['activity', 'calendar', 'drafts'] },
			{ immediate: true }
		);
		await queryClient.invalidateQueries({ queryKey: publicationReviewKeys.list(workspaceId, id) });
	}
	async function send() {
		if (!post || busy || !reviewerId) return;
		const target = post,
			current = scope();
		busy = true;
		error = '';
		try {
			const result = await client.POST('/publications/{id}/reviews', {
				params: { path: { id: target.id } },
				body: { expected_revision: target.revision, reviewer_id: reviewerId, note }
			});
			if (result.error) throw apiProblem(result);
			await reconcile(target.id, current);
			if (!current()) return;
			const approver = clients.find((member) => member.user_id === reviewerId);
			note = '';
			open = false;
			showToast(
				m.review_batch_sent_one({ client: approver ? memberName(approver) : '' }),
				'success'
			);
		} catch (cause) {
			if (current()) error = toUserMessage(cause, m.review_failed());
		} finally {
			if (current()) busy = false;
		}
	}
	async function decide(decision: 'approved' | 'changes_requested') {
		if (!post || !latest || !canDecide || busy) return;
		const target = post,
			request = latest,
			current = scope();
		busy = true;
		error = '';
		try {
			const result = await client.PUT('/publications/{id}/reviews/{review_id}', {
				params: { path: { id: target.id, review_id: request.id } },
				body: { expected_epoch: request.epoch, decision, feedback }
			});
			if (result.error) throw apiProblem(result);
			if (decision === 'approved' && current()) tellApproval(result.data);
			await reconcile(target.id, current);
		} catch (cause) {
			if (current()) error = toUserMessage(cause, m.review_failed());
		} finally {
			if (current()) busy = false;
		}
	}
	// PostMovo fork: an approved post is scheduled, so there is nothing left to do here.
	function tellApproval(review: PublicationReview) {
		if (review.problem) {
			held = approvedWords(review);
			return;
		}
		open = false;
		showToast(approvedWords(review), 'success');
	}
	$effect(() => {
		if (!openRequest) return;
		openRequest = false;
		void show();
	});
	function stateLabel(state: string) {
		return state === 'approved'
			? m.review_approved()
			: state === 'pending'
				? m.review_pending()
				: state === 'changes_requested'
					? m.review_changes_requested()
					: m.review_needs_review();
	}
</script>

{#if trigger && (reviewState || (canEdit && workspaceCtx.currentWorkspace?.client_reviews_enabled && clients.length))}
	<Button type="button" variant="outline" onclick={() => void show()}
		>{reviewState ? stateLabel(reviewState) : m.review_send()}</Button
	>
{/if}
<Dialog.Root bind:open>
	<Dialog.Content class="flex max-h-[calc(100dvh-2rem)] flex-col overflow-hidden sm:max-w-2xl">
		<Dialog.Header
			><Dialog.Title>{m.common_client_review()}</Dialog.Title><Dialog.Description
				>{m.review_description()}</Dialog.Description
			></Dialog.Header
		>
		<div class="min-h-0 space-y-5 overflow-y-auto">
			{#if error || reviews.error}<InlineNotice
					tone="error"
					message={error || m.review_failed()}
				/><Button
					variant="outline"
					onclick={() => {
						void show();
						void reviews.refetch();
					}}
					disabled={busy}>{m.common_retry()}</Button
				>{/if}
			{#if held}<InlineNotice tone="warning" message={held} />{/if}
			{#if busy && !post}<p role="status">{m.common_loading()}</p>{/if}
			{#if post}
				{#if post.review_state}<p class="font-medium" role="status">
						{stateLabel(post.review_state)}
					</p>{/if}
				{#if latest}
					{#if latest.note}<p class="text-sm whitespace-pre-wrap">{latest.note}</p>{/if}
					{#if latest.feedback}<p class="text-sm whitespace-pre-wrap">{latest.feedback}</p>{/if}
				{/if}
				{#if canDecide}
					<PublicationReviewPreview
						publication={latest!.snapshot}
						accounts={accounts.data ?? []}
						approving
					/>
					<label class="grid gap-2 text-sm"
						>{m.review_feedback()}<Textarea
							bind:value={feedback}
							maxlength={4000}
							disabled={busy}
						/></label
					>
					<div class="flex flex-wrap gap-2">
						<Button
							onclick={() => void decide('approved')}
							disabled={busy || accounts.isPending || Boolean(accounts.error)}
							>{approveLabel(latest!.snapshot)}</Button
						><Button
							variant="outline"
							onclick={() => void decide('changes_requested')}
							disabled={busy || !feedback.trim()}>{m.review_request_changes()}</Button
						>
					</div>
				{:else if canSend}
					<div class="grid gap-2 text-sm">
						<span>{m.settings_role_approver()}</span>
						<AppSelect
							value={reviewerId}
							options={clients.map((member) => ({
								value: member.user_id,
								label: memberName(member)
							}))}
							onValueChange={(value) => (reviewerId = value)}
							ariaLabel={m.review_client()}
							placeholder={m.review_client()}
							disabled={busy}
						/>
					</div>
					<label class="grid gap-2 text-sm"
						>{m.review_note()}<Textarea bind:value={note} maxlength={4000} disabled={busy} /></label
					>
					<PublicationReviewPreview publication={post} accounts={accounts.data ?? []} approving />
				{:else if canEdit && post.status === 'scheduled'}<p class="text-sm">
						{m.review_cancel_schedule()}
					</p>{/if}
				{#if (reviews.data?.length ?? 0) > 0}<Disclosure summary={m.review_history()}>
						<div class="mt-3 grid gap-4">
							{#each reviews.data ?? [] as review (review.id)}<article
									class="space-y-2 border-t pt-3"
								>
									<p class="text-sm">
										{dotted([
											new Date(review.created_at).toLocaleString(),
											review.decision ? stateLabel(review.decision) : m.review_pending()
										])}
									</p>
									{#if !review.current}<p class="text-xs text-muted-foreground">
											{m.review_previous_version()}
										</p>{/if}
									<p class="text-sm whitespace-pre-wrap">{review.feedback || review.note}</p>
									<Disclosure summary={m.review_submitted_version()}>
										<PublicationReviewPreview
											publication={review.snapshot}
											accounts={accounts.data ?? []}
										/>
									</Disclosure>
								</article>{/each}
						</div>
					</Disclosure>{/if}
			{/if}
		</div>
		{#if canSend}
			<Dialog.Footer>
				<Button onclick={() => void send()} disabled={busy || !reviewerId}>{m.review_send()}</Button
				>
			</Dialog.Footer>
		{/if}
	</Dialog.Content>
</Dialog.Root>
