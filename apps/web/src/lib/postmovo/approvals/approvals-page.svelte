<script lang="ts">
	// The posts that wait for this person's approval, as a table. A click opens
	// one as it will look on its networks, with the decision at the foot;
	// chosen ones, or all, are approved together after a question.
	import { onDestroy } from 'svelte';
	import { createQuery } from '@tanstack/svelte-query';
	import {
		OpenPostQueryError,
		workspaceAccountsQueryOptions,
		type PublicationReview
	} from '@openpost/query-catalog';
	import { Button } from '@openpost/ui/components/button';
	import * as Dialog from '@openpost/ui/components/dialog';
	import * as Toolbar from '@openpost/ui/components/toolbar';
	import { isConfinedApprover } from '#lib/app-navigation.ts';
	import EmptyState from '#lib/components/empty-state.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import ListSearch from '#lib/components/list-search.svelte';
	import PageContainer from '#lib/components/page-container.svelte';
	import { toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { queryAPI } from '#lib/query/api.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { showToast } from '#lib/toast.ts';
	import type { MoreAction } from '../kit/actions.ts';
	import DataTable from '../kit/data-table.svelte';
	import PageNote from '../kit/page-note.svelte';
	import SelectionBar from '../kit/selection-bar.svelte';
	import type { TableColumn } from '../kit/table.ts';
	import { approveLabel, keepsItsTime } from '../publish/approved-send.ts';
	import { createPostDates } from '../publish/post-dates.ts';
	import PostNetworks from '../publish/post-networks.svelte';
	import PostPicture from '../publish/post-picture.svelte';
	import { postRow } from '../publish/post-row.ts';
	import { excerptText, sharedTitle } from '../publish/post-title.ts';
	import { publishTimeZone } from '../publish/view-zone.svelte.ts';
	import ApprovalDrawer from './approval-drawer.svelte';
	import { ApprovalInbox, type ApprovalDecision } from './approval-inbox.svelte.ts';

	let { workspaceId }: { workspaceId: string } = $props();

	// The route draws a page of its own for each workspace.
	// svelte-ignore state_referenced_locally
	const inbox = new ApprovalInbox(workspaceId);
	onDestroy(() => inbox.dispose());
	const query = inbox.query;
	// An approver from outside cannot read the workspace's channels; posts carry their names.
	const accounts = createQuery(() => ({
		...workspaceAccountsQueryOptions(queryAPI, workspaceId),
		enabled: Boolean(workspaceId) && !isConfinedApprover(workspaceCtx.currentWorkspace)
	}));
	const accountByID = $derived(
		new Map((accounts.data ?? []).map((account) => [account.id, account]))
	);
	const dates = $derived(createPostDates(publishTimeZone()));
	const status = $derived(
		query.error instanceof OpenPostQueryError ? query.error.status : undefined
	);
	const blocked = $derived(
		status === 403 ? m.review_inbox_forbidden() : status === 503 ? m.review_inbox_disabled() : ''
	);

	const textOf = ({ snapshot }: PublicationReview) =>
		sharedTitle(snapshot) || excerptText(snapshot) || m.common_untitled_post();
	const channelsOf = ({ snapshot }: PublicationReview) =>
		postRow(snapshot, { accountByID, paused: new Set() }).channels;

	let search = $state('');
	const rows = $derived.by(() => {
		const wanted = search.trim().toLowerCase();
		if (!wanted) return inbox.items;
		return inbox.items.filter((review) =>
			[
				textOf(review),
				excerptText(review.snapshot),
				review.requested_by_name,
				...channelsOf(review).map((channel) => channel.name)
			].some((words) => words?.toLowerCase().includes(wanted))
		);
	});

	let selected = $state<string[]>([]);
	const chosen = $derived(rows.filter((review) => selected.includes(review.id)));
	/** What the question before approving is about. */
	let asked = $state.raw<readonly PublicationReview[]>([]);
	let confirmOpen = $state(false);
	function askToApprove(reviews: readonly PublicationReview[]) {
		asked = reviews.filter((review) => inbox.canDecide(review));
		confirmOpen = true;
	}
	async function approveAsked() {
		confirmOpen = false;
		await inbox.approve(asked);
		selected = [];
	}

	let openedID = $state('');
	let asking = $state(false);
	let failure = $state('');
	/** Written but not sent, so it stays while someone looks at other posts. */
	const feedback = $state<Record<string, string>>({});
	const openedIndex = $derived(rows.findIndex((review) => review.id === openedID));
	const opened = $derived(rows[openedIndex] ?? null);
	function open(review: PublicationReview, forChanges = false) {
		openedID = review.id;
		asking = forChanges;
		failure = '';
	}
	function neighbour(offset: number) {
		const review = openedIndex < 0 ? undefined : rows[openedIndex + offset];
		return review && (() => open(review));
	}
	async function decide(review: PublicationReview, decision: ApprovalDecision) {
		if (inbox.busy) return;
		failure = '';
		try {
			await inbox.decide(review, decision, feedback[review.id] ?? '');
			if (openedID === review.id) openedID = '';
		} catch (cause) {
			const words = toUserMessage(cause, m.review_failed());
			if (openedID === review.id) failure = words;
			else showToast(words, 'error');
		}
	}

	function actionsFor(review: PublicationReview): MoreAction[] {
		const look: MoreAction = {
			id: 'details',
			label: m.common_details(),
			icon: 'eye',
			run: () => open(review)
		};
		if (!inbox.canDecide(review)) return [look];
		return [
			look,
			{
				id: 'approve',
				label: approveLabel(review.snapshot),
				icon: 'check',
				run: () => void decide(review, 'approved')
			},
			{
				id: 'changes',
				label: m.review_request_changes(),
				icon: 'edit',
				run: () => open(review, true)
			}
		];
	}

	const columns: TableColumn<PublicationReview>[] = [
		{
			id: 'content',
			label: m.settings_instance_content(),
			cell: content,
			fill: true,
			min: '18rem'
		},
		{ id: 'platforms', label: m.calendar_platform_filter(), cell: networks },
		{ id: 'planned', label: m.review_goes_out(), cell: planned },
		{ id: 'sent', label: m.review_sent_by(), cell: sent }
	];
	const moment = (at: string) => `${dates.day(at)}, ${dates.time(at)}`;
	function sentLine(review: PublicationReview) {
		const date = moment(review.created_at);
		const name = review.requested_by_name;
		return name ? m.review_inbox_sent_by({ name, date }) : m.review_inbox_sent_at({ date });
	}
</script>

<svelte:head>
	<title>{m.postmovo_publish_approvals()} - PostMovo</title>
</svelte:head>

{#snippet content(review: PublicationReview)}
	<button
		type="button"
		class="flex w-full min-w-0 items-center gap-2 rounded-sm text-start focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
		onclick={() => open(review)}
	>
		<PostPicture publication={review.snapshot} size={32} />
		<span dir="auto" class="min-w-0 flex-1 truncate">{textOf(review)}</span>
		{#if !inbox.canDecide(review)}
			<span class="max-w-1/2 shrink-0 truncate text-warning-foreground"
				>{m.review_changed_after_sent()}</span
			>
		{/if}
	</button>
{/snippet}
{#snippet networks(review: PublicationReview)}<PostNetworks
		channels={channelsOf(review)}
	/>{/snippet}
{#snippet when(at: string)}
	<span class="whitespace-nowrap"
		>{dates.day(at)} <span class="text-muted-foreground">{dates.time(at)}</span></span
	>
{/snippet}
{#snippet planned(review: PublicationReview)}
	{#if keepsItsTime(review.snapshot)}
		{@render when(review.snapshot.scheduled_at ?? '')}
	{:else}{m.postmovo_when_queue()}{/if}
{/snippet}
{#snippet sent(review: PublicationReview)}
	<span class="whitespace-nowrap"
		>{review.requested_by_name || '–'}
		<span class="text-muted-foreground">{dates.day(review.created_at)}</span></span
	>
{/snippet}

<PageContainer
	title={m.postmovo_publish_approvals()}
	themeIconRole="check"
	loading={!workspaceId || query.isPending}
	loadingLayout="list"
>
	<div data-slot="page-stack">
		{#each inbox.held as notice, index (index)}
			<InlineNotice tone="warning" message={notice} />
		{/each}
		{#each inbox.notices as notice (notice)}<InlineNotice tone="info" message={notice} />{/each}
		{#if blocked}
			<EmptyState themeIconRole="lock" title={blocked} />
		{:else if query.error && !query.data}
			<InlineNotice tone="error" message={toUserMessage(query.error, m.review_inbox_load_failed())}>
				{#snippet actions()}
					<Button variant="outline" onclick={() => void query.refetch()}>{m.common_retry()}</Button>
				{/snippet}
			</InlineNotice>
		{:else if inbox.items.length === 0}
			<EmptyState
				themeIconRole="check"
				title={m.review_inbox_empty_title()}
				description={m.review_inbox_empty_description()}
				size="lg"
			/>
		{:else}
			{#if chosen.length}
				{@const ready = chosen.some((review) => inbox.canDecide(review))}
				<SelectionBar count={chosen.length} onclear={() => (selected = [])}>
					<Button
						variant="outline"
						disabled={inbox.busy || !ready}
						title={ready ? undefined : m.review_changed_after_sent()}
						onclick={() => askToApprove(chosen)}>{m.cli_authorize_approve()}</Button
					>
				</SelectionBar>
			{:else}
				<Toolbar.Root>
					<Toolbar.Fill>
						<ListSearch
							label={m.postmovo_composer_reuse_search()}
							clearLabel={m.posts_clear_search()}
							bind:value={search}
							onclear={() => (search = '')}
						/>
					</Toolbar.Fill>
					{#if inbox.approvable.length > 1}
						<Button
							variant="focal"
							disabled={inbox.busy}
							onclick={() => askToApprove(inbox.approvable)}>{m.review_approve_all()}</Button
						>
					{/if}
				</Toolbar.Root>
			{/if}
			<DataTable
				label={m.postmovo_publish_approvals()}
				{rows}
				{columns}
				rowId={(review) => review.id}
				rowName={textOf}
				selectable
				bind:selected
				onopen={(review) => open(review)}
				actions={actionsFor}
				muted={(review) => !inbox.canDecide(review)}
				empty={m.stock_media_empty()}
				testId="approvals-table"
				rowTestId="approval-row"
			/>
			<PageNote
				>{query.data?.has_more ? m.review_inbox_has_more() : m.review_inbox_description()}</PageNote
			>
		{/if}
	</div>
</PageContainer>

<ApprovalDrawer
	review={opened}
	accounts={accounts.data ?? []}
	sent={opened ? sentLine(opened) : ''}
	decidable={Boolean(opened && inbox.canDecide(opened))}
	busy={inbox.busy}
	{failure}
	bind:feedback={() => feedback[openedID] ?? '', (words) => (feedback[openedID] = words)}
	bind:asking
	previous={neighbour(-1)}
	next={neighbour(1)}
	ondecide={(decision) => opened && void decide(opened, decision)}
	onclose={() => (openedID = '')}
/>

<Dialog.Root bind:open={confirmOpen}>
	<Dialog.Content class="sm:max-w-md">
		<Dialog.Header>
			<Dialog.Title>{m.review_approve_all()}</Dialog.Title>
			<Dialog.Description
				>{m.review_approve_all_confirm({ count: asked.length })}</Dialog.Description
			>
		</Dialog.Header>
		<Dialog.Footer>
			<Button variant="outline" onclick={() => (confirmOpen = false)}>{m.common_cancel()}</Button>
			<Button variant="focal" disabled={inbox.busy} onclick={() => void approveAsked()}
				>{m.review_approve_all()}</Button
			>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
