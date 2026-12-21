<script lang="ts">
	// PostMovo fork: Buffer's Publish page. Queue, Drafts and Sent tabs over
	// upstream's publication lists, one card per channel, free posting slots
	// between queued posts, and the channel filter the sidebar links to.
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { onDestroy, type Component } from 'svelte';
	import { createInfiniteQuery, createQuery } from '@tanstack/svelte-query';
	import {
		activityPublicationsInfiniteQueryOptions,
		analyticsOverviewQueryOptions,
		workspaceAccountsQueryOptions,
		type ActivityPublicationBucket
	} from '@openpost/query-catalog';
	import { Button } from '@openpost/ui/components/button';
	import { ProtectedIcon, ThemeIcon } from '@openpost/ui/themes/icons/index';
	import type { SocialAccount } from '#lib/api/client.ts';
	import { client } from '#lib/api/client.ts';
	import { resolveAppPath } from '#lib/app-path.ts';
	import DestructiveConfirmDialog from '#lib/components/destructive-confirm-dialog.svelte';
	import EmptyState from '#lib/components/empty-state.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import ObjectActionsMenu from '#lib/components/object-actions-menu.svelte';
	import PageContainer from '#lib/components/page-container.svelte';
	import SocialAccountAvatar from '#lib/components/social-account-avatar.svelte';
	import PlanDraftDialog from '#lib/calendar/plan-draft-dialog.svelte';
	import type { PlannableDraft } from '#lib/calendar/draft-plan.ts';
	import { createComposerPublicationClient } from '#lib/composer/publication-client.ts';
	import { deliveryRecoveryAction } from '#lib/delivery-presentation.ts';
	import type { DestructiveActionOutcome } from '#lib/destructive-action-outcome.ts';
	import { requestDestructiveAction } from '#lib/destructive-action.ts';
	import { toUserMessage } from '#lib/errors.ts';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import {
		copyPublicationLink,
		duplicatePublicationAsDraft
	} from '#lib/publications/post-actions.ts';
	import { publicationDeleteKind, publicationMenuEntries } from '#lib/publications/post-menu.ts';
	import { queryAPI } from '#lib/query/api.ts';
	import { ui } from '#lib/stores/ui.svelte.ts';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';
	import { showToast } from '#lib/toast.ts';
	import { formatSocialAccountName } from '#lib/utils.ts';
	import {
		channelNeedsReconnect,
		channelQueueCountsQueryOptions,
		queuePausesQueryOptions
	} from '#lib/postmovo/shell.ts';
	import { resumeQueue } from '#lib/postmovo/channels/queue-pause.ts';
	import { addToQueue, channelFreeSlotsQueryOptions, refreshPublishViews } from './api.ts';
	import { tagAssignmentsQueryOptions, tagsQueryOptions } from '../tags/api.ts';
	import PostTagsDialog from '../tags/post-tags-dialog.svelte';
	import TagFilter from '../tags/tag-filter.svelte';
	import { Zap } from '@lucide/svelte';
	import PaidFeatureNotice from '../billing/paid-feature-notice.svelte';
	import { createPlanStanding } from '../billing/plan-standing.svelte.ts';
	import { matchesTags, tagIndex, tagsFor } from '../tags/tags.ts';
	import ChannelGoal from './channel-goal.svelte';
	import SaveViewButton from '#lib/postmovo/views/save-view-button.svelte';
	import PostCard from './post-card.svelte';
	import NetworkDeleteDialog from './network-delete-dialog.svelte';
	import {
		networkDeleteMenuEntry,
		networkPresence,
		offNetwork,
		withNetworkDeleteEntry
	} from './network-deletion.ts';
	import { numbersByRendition } from './post-numbers.ts';
	import PostStats from './post-stats.svelte';
	import { openComposerDialog } from '#lib/postmovo/composer/composer-modal.ts';
	import { getPlatformName } from '#lib/utils.ts';
	import { analyticsQueryAPI } from '#lib/query/analytics.ts';
	import PublishCalendar from './publish-calendar.svelte';
	import type { CalendarPost } from './calendar.ts';
	import PublishViewSwitch from './publish-view-switch.svelte';
	import ChannelFilter from './channel-filter.svelte';
	import { channelSelection, channelSelectionParams } from './channel-filter.ts';
	import { inChannels } from './calendar.ts';
	import { postMatchesSearch, searchWords } from './post-search.ts';
	import { Input } from '@openpost/ui/components/input';
	import {
		createdWith,
		dayInZone,
		newPostHref,
		otherDestinations,
		postText,
		publishTabFromURL,
		limitSlots,
		queueDays,
		renditionTime,
		type Publication,
		type PublishTab,
		type QueueSlot,
		type Rendition
	} from './queue.ts';

	const dayMs = 86_400_000;
	const slotWindowStep = 7;
	const slotWindowMax = 42;

	let { view = 'list' }: { view?: 'list' | 'calendar' } = $props();

	const workspace = $derived(workspaceCtx.currentWorkspace);
	const workspaceId = $derived(workspace?.id ?? '');
	const canEdit = $derived(Boolean(workspace?.can_edit));
	const settingsLoaded = $derived(workspaceCtx.settingsWorkspaceID === workspaceId);
	const timeZone = $derived(settingsLoaded ? workspaceCtx.settings.timezone || 'UTC' : 'UTC');
	const tab = $derived(publishTabFromURL(page.url));
	const channel = $derived(page.url.searchParams.get('channel') ?? '');
	// The channels the filter keeps; null keeps every channel.
	const channels = $derived(channelSelection(page.url));

	// Free slots are read for the next week; the queue suggests the next
	// `slotStep` open times, more per "More recommended times", reading further
	// weeks once those run out.
	const slotStep = 6;
	let slotDays = $state(slotWindowStep);
	let slotLimit = $state(slotStep);
	let now = $state(Date.now());
	const clock = setInterval(() => (now = Date.now()), 60_000);
	onDestroy(() => clearInterval(clock));
	$effect(() => {
		void workspaceId;
		void channel;
		slotDays = slotWindowStep;
		slotLimit = slotStep;
	});
	// Whole hours keep the query key steady; the server drops slots already past.
	const slotsFrom = $derived(new Date(Math.floor(now / 3_600_000) * 3_600_000).toISOString());
	const slotsTo = $derived(new Date(Date.parse(slotsFrom) + slotDays * dayMs).toISOString());

	const accountsQuery = createQuery(() => workspaceAccountsQueryOptions(queryAPI, workspaceId));
	const accounts = $derived<SocialAccount[]>(accountsQuery.data ?? []);
	const accountByID = $derived(new Map(accounts.map((account) => [account.id, account])));
	function needsReconnectByID(accountID: string): boolean {
		const account = accountByID.get(accountID);
		return account !== undefined && channelNeedsReconnect(account);
	}
	// A channel picked from the sidebar heads the page, as Buffer's channel page.
	const channelAccount = $derived(channel ? accountByID.get(channel) : undefined);

	function bucketQuery(bucket: ActivityPublicationBucket, limit: number) {
		return createInfiniteQuery(() =>
			activityPublicationsInfiniteQueryOptions(queryAPI, workspaceId, bucket, { limit })
		);
	}
	const scheduledQuery = bucketQuery('scheduled', 100);
	const draftQuery = bucketQuery('draft', 40);
	const publishedQuery = bucketQuery('published', 40);
	const failedQuery = bucketQuery('failed', 40);
	const slotsQuery = createQuery(() => ({
		...channelFreeSlotsQueryOptions(workspaceId, slotsFrom, slotsTo),
		enabled: Boolean(workspaceId) && canEdit && view === 'list' && tab === 'queue'
	}));
	const countsQuery = createQuery(() => ({
		...channelQueueCountsQueryOptions(workspaceId),
		enabled: Boolean(workspaceId)
	}));

	type BucketQuery = typeof scheduledQuery;
	function items(query: BucketQuery): Publication[] {
		const seen = new Set<string>();
		const list: Publication[] = [];
		for (const result of query.data?.pages ?? []) {
			for (const publication of result.items) {
				if (seen.has(publication.id)) continue;
				seen.add(publication.id);
				list.push(publication);
			}
		}
		return list;
	}
	function total(query: BucketQuery) {
		return query.data?.pages[0]?.total ?? 0;
	}

	// PostMovo: Buffer's Pause queue.
	const pausesQuery = createQuery(() => queuePausesQueryOptions(workspaceId));
	const pausedChannels = $derived(
		new Set((pausesQuery.data ?? []).map((pause) => pause.social_account_id))
	);
	let resuming = $state(false);
	async function resumeChannel() {
		resuming = true;
		try {
			await resumeQueue(workspaceId, channel);
		} finally {
			resuming = false;
		}
	}
	const inChannel = (rendition: Rendition) => inChannels(channels, rendition.social_account_id);

	// Tags: the filter keeps posts carrying any chosen tag.
	const tagsQuery = createQuery(() => tagsQueryOptions(workspaceId));
	const tagAssignments = createQuery(() => tagAssignmentsQueryOptions(workspaceId));
	const tagList = $derived(tagsQuery.data ?? []);
	const postTags = $derived(tagIndex(tagAssignments.data).posts);
	const tagFilter = $derived((page.url.searchParams.get('tags') ?? '').split(',').filter(Boolean));
	// Search filters the list and the calendar as the words are typed; the URL
	// keeps them once typing pauses.
	let search = $state(page.url.searchParams.get('q') ?? '');
	const words = $derived(searchWords(search));
	$effect(() => {
		const value = search.trim();
		if (value === (page.url.searchParams.get('q') ?? '')) return;
		const pause = setTimeout(() => setFilterParams({ q: value }), 400);
		return () => clearTimeout(pause);
	});
	const filtering = $derived(Boolean(channels || tagFilter.length || words.length));
	const tagged = (publication: Publication) =>
		matchesTags(postTags.get(publication.id), tagFilter) && postMatchesSearch(publication, words);
	function selectTags(ids: string[]) {
		const url = new URL(page.url.href);
		if (ids.length) url.searchParams.set('tags', ids.join(','));
		else url.searchParams.delete('tags');
		void goto(url, { replace: true, reset: false });
	}
	let tagsOpen = $state(false);
	let taggingId = $state('');

	const days = $derived(
		queueDays<Rendition, Publication>({
			publications: items(scheduledQuery).filter(tagged),
			slots: canEdit && !words.length && !tagFilter.length ? (slotsQuery.data ?? []) : [],
			timeZone,
			channels
		})
	);
	const queue = $derived(limitSlots(days, slotLimit));
	function moreTimes() {
		slotLimit += slotStep;
		if (queue.hidden < slotStep) slotDays = Math.min(slotWindowMax, slotDays + slotWindowStep);
	}
	const drafts = $derived(
		items(draftQuery).filter(
			(publication) =>
				tagged(publication) && (!channels || (publication.renditions ?? []).some(inChannel))
		)
	);
	// Buffer's Approvals tab: drafts sent for approval that are not approved
	// yet. Approval comes with the Team plan, as Buffer's.
	const plan = createPlanStanding(() => workspaceId);
	const approvalsLocked = $derived(plan.enabled && plan.plan !== 'team');
	const waitingApproval = $derived(
		drafts.filter(
			(publication) =>
				publication.review_state === 'pending' ||
				publication.review_state === 'needs_review' ||
				publication.review_state === 'changes_requested'
		)
	);
	const listedDrafts = $derived(tab === 'approvals' ? waitingApproval : drafts);
	// The calendar's "No date" list: drafts that have no day yet.
	const undatedDrafts = $derived(
		drafts.filter((publication) => publication.status === 'draft' && !publication.scheduled_at)
	);
	const failedCards = $derived(
		items(failedQuery)
			.filter(tagged)
			.flatMap((publication) =>
				(publication.renditions ?? [])
					.filter((rendition) => rendition.status === 'failed' && inChannel(rendition))
					.map((rendition) => ({ publication, rendition }))
			)
	);
	const sentCards = $derived(
		items(publishedQuery)
			.filter(tagged)
			.flatMap((publication) =>
				(publication.renditions ?? [])
					.filter((rendition) => rendition.status === 'published' && inChannel(rendition))
					.map((rendition) => ({ publication, rendition }))
			)
	);
	// Sent posts grouped by the day they went out, newest first as listed.
	type SentCard = (typeof sentCards)[number];
	const sentDays = $derived.by(() => {
		const days = new Map<string, SentCard[]>();
		for (const card of sentCards) {
			const at = card.publication.actual_run_at || renditionTime(card.publication, card.rendition);
			const day = at ? dayInZone(at, timeZone) : '';
			days.set(day, [...(days.get(day) ?? []), card]);
		}
		return [...days].map(([day, cards]) => ({ day, cards }));
	});
	// Sent posts show their numbers from Insights, read from the oldest one on
	// the page to today.
	const sentFrom = $derived(
		sentCards
			.map(
				(card) => card.publication.actual_run_at || renditionTime(card.publication, card.rendition)
			)
			.filter(Boolean)
			.map((at) => dayInZone(at, timeZone))
			.sort()[0] ?? ''
	);
	const numbersQuery = createInfiniteQuery(() => ({
		...analyticsOverviewQueryOptions(analyticsQueryAPI, workspaceId, {
			days: 0,
			from: sentFrom,
			to: dayInZone(new Date(), timeZone),
			accountId: channel,
			sort: 'newest',
			limit: 100
		}),
		enabled: Boolean(workspaceId) && view === 'list' && tab === 'sent' && sentFrom !== ''
	}));
	const sentNumbers = $derived(numbersByRendition(numbersQuery.data?.pages ?? []));

	const queuedCounts = $derived(
		new Map((countsQuery.data ?? []).map((count) => [count.social_account_id, count.queued]))
	);
	const tabCounts = $derived<Record<PublishTab, number>>({
		queue:
			tagFilter.length || words.length
				? days.reduce((sum, day) => sum + day.entries.filter((e) => e.kind === 'post').length, 0)
				: channels
					? channels.reduce((sum, id) => sum + (queuedCounts.get(id) ?? 0), 0)
					: [...queuedCounts.values()].reduce((sum, count) => sum + count, 0),
		drafts: filtering ? drafts.length : total(draftQuery),
		approvals: waitingApproval.length,
		sent: filtering ? sentCards.length : total(publishedQuery)
	});
	const tabs: { id: PublishTab; label: () => string }[] = [
		{ id: 'queue', label: m.postmovo_publish_queue },
		{ id: 'drafts', label: m.common_drafts },
		{ id: 'approvals', label: m.postmovo_publish_approvals },
		{ id: 'sent', label: m.messages_sent_status }
	];

	const disconnected = $derived(
		accounts.filter((account) => channelNeedsReconnect(account) && inChannels(channels, account.id))
	);
	const zoneName = $derived(timeZone.split('/').at(-1)?.replaceAll('_', ' ') ?? timeZone);

	const activeQuery = $derived(
		tab === 'queue' ? scheduledQuery : tab === 'sent' ? publishedQuery : draftQuery
	);
	const initialLoading = $derived(
		Boolean(workspaceId) && (accountsQuery.isPending || (view === 'list' && activeQuery.isPending))
	);
	const loadError = $derived(
		view === 'list' && (activeQuery.isError || (tab === 'sent' && failedQuery.isError))
			? m.activity_failed_posts()
			: ''
	);

	function channelName(account: SocialAccount | undefined, platform = '') {
		return (
			formatSocialAccountName(account?.account_username, account?.platform ?? platform) ||
			account?.slug ||
			platform
		);
	}
	function renditionChannelName(rendition: Rendition) {
		return channelName(accountByID.get(rendition.social_account_id), rendition.platform);
	}
	function postHref(publication: Publication) {
		return resolveAppPath(`/publications/${encodeURIComponent(publication.id)}`);
	}
	// Posts the edit page opens in the composer rather than as a read-only
	// record, as `routes/publications/[id]` decides.
	function editableInComposer(publication: Publication) {
		return (
			canEdit &&
			(publication.status === 'draft' || publication.status === 'scheduled') &&
			!publication.renditions?.some((rendition) => rendition.delivery !== undefined)
		);
	}
	// Older notification and email links name a post as ?publication=<id>:
	// send them on to the post's own page.
	$effect(() => {
		const id = page.url.searchParams.get('publication');
		if (id) void goto(resolveAppPath(`/publications/${encodeURIComponent(id)}`), { replace: true });
	});
	// Tabs always lead to the list, keeping the workspace and channel.
	function tabHref(target: PublishTab) {
		const params = new URLSearchParams();
		for (const key of ['workspace_id', 'channel', 'channels', 'tags', 'q']) {
			const value = page.url.searchParams.get(key);
			if (value) params.set(key, value);
		}
		if (target !== 'queue') params.set('tab', target);
		const query = params.toString();
		return resolveAppPath(query ? `/publications?${query}` : '/publications');
	}
	function setFilterParams(changes: Record<string, string>) {
		const url = new URL(page.url.href);
		for (const [key, value] of Object.entries(changes)) {
			if (value) url.searchParams.set(key, value);
			else url.searchParams.delete(key);
		}
		void goto(url, { replace: true, reset: false });
	}
	function selectChannels(ids: string[]) {
		setFilterParams(
			channelSelectionParams(
				ids,
				accounts.map((account) => account.id)
			)
		);
	}

	function formatTime(at: string) {
		return new Date(at).toLocaleTimeString(getLocaleTag(), {
			hour: 'numeric',
			minute: '2-digit',
			timeZone
		});
	}
	function formatDay(at: string | undefined) {
		if (!at) return '';
		return new Date(at).toLocaleDateString(getLocaleTag(), {
			month: 'short',
			day: 'numeric',
			timeZone
		});
	}
	function formatDateTime(at: string | undefined) {
		if (!at) return '';
		return new Date(at).toLocaleString(getLocaleTag(), {
			month: 'short',
			day: 'numeric',
			hour: 'numeric',
			minute: '2-digit',
			timeZone
		});
	}
	function dayLabel(day: string) {
		// Noon UTC of the day formats as that day in any locale.
		const date = new Date(`${day}T12:00:00Z`);
		const short = date.toLocaleDateString(getLocaleTag(), {
			month: 'short',
			day: 'numeric',
			timeZone: 'UTC'
		});
		const today = dayInZone(new Date(now), timeZone);
		if (day === today) return m.postmovo_publish_today({ date: short });
		if (day === dayInZone(new Date(now + dayMs), timeZone)) {
			return m.postmovo_publish_tomorrow({ date: short });
		}
		return date.toLocaleDateString(getLocaleTag(), {
			weekday: 'long',
			month: 'short',
			day: 'numeric',
			timeZone: 'UTC'
		});
	}
	function alsoOn(publication: Publication, rendition: Rendition) {
		return otherDestinations(publication, rendition)
			.map((other) => {
				const at = renditionTime(publication, other);
				const name = renditionChannelName(other);
				return at ? `${name} · ${formatDateTime(at)}` : name;
			})
			.join(', ');
	}
	// Refresh connection opens the connect dialog straight on the channel's
	// network sign-in; the dialog loads on first use.
	type ConnectDialogProps = {
		open?: boolean;
		onConnected: (accountIDs: string[]) => void;
		platform?: string;
	};
	let ConnectDialog = $state.raw<Component<ConnectDialogProps, object, 'open'>>();
	let reconnectOpen = $state(false);
	let reconnectPlatform = $state('');
	const canConnect = $derived(Boolean(workspaceCtx.currentWorkspace?.can_connect));
	async function reconnect(accountId: string) {
		reconnectPlatform = accountByID.get(accountId)?.platform ?? '';
		ConnectDialog ??= (await import('#lib/components/compose/composer-connect-dialog.svelte'))
			.default;
		reconnectOpen = true;
	}

	function newPost() {
		if (ui.startNewPost()) void goto(resolveAppPath('/'));
	}

	function startSlotPost(event: MouseEvent) {
		if (!ui.startNewPost()) event.preventDefault();
	}

	let busy = $state('');

	async function shareNow(publication: Publication) {
		busy = `share:${publication.id}`;
		try {
			await createComposerPublicationClient(publication.workspace_id).publishNow(
				publication.id,
				publication.revision
			);
			refreshPublishViews(publication.workspace_id);
			showToast(m.postmovo_publish_shared(), 'success');
		} catch (cause) {
			showToast(toUserMessage(cause, m.postmovo_publish_share_failed()), 'error');
		} finally {
			busy = '';
		}
	}

	async function queueDraft(publication: Publication) {
		busy = `queue:${publication.id}`;
		try {
			await addToQueue(publication);
			showToast(m.postmovo_publish_queued(), 'success');
		} catch (cause) {
			showToast(toUserMessage(cause, m.postmovo_publish_queue_failed()), 'error');
		} finally {
			busy = '';
		}
	}

	async function retry(publication: Publication, rendition: Rendition) {
		busy = `retry:${rendition.id}`;
		try {
			await createComposerPublicationClient(publication.workspace_id).retry(
				publication.id,
				rendition.social_account_id,
				rendition.target_key
			);
			refreshPublishViews(publication.workspace_id);
			showToast(m.activity_retry_queued(), 'success');
		} catch (cause) {
			showToast(toUserMessage(cause, m.activity_delivery_failed()), 'error');
		} finally {
			busy = '';
		}
	}

	// A validation failure cannot pass on retry: edit a copy of the post instead.
	const editRetryKeys = new Map<string, string>();
	async function editAndRetry(publication: Publication) {
		let key = editRetryKeys.get(publication.id);
		if (!key) {
			key = crypto.randomUUID();
			editRetryKeys.set(publication.id, key);
		}
		const outcome = await duplicatePublicationAsDraft(publication, {
			idempotencyKey: key,
			failureMessage: m.publication_edit_retry_failed()
		});
		if (outcome.status === 'failed') showToast(outcome.message, 'error');
		if (outcome.status === 'created') await openComposerDialog(postHref(outcome.draft));
	}

	function needsEdit(rendition: Rendition) {
		return rendition.error_action === 'edit' || rendition.delivery?.error_kind === 'validation';
	}

	async function dismissFailure(publication: Publication) {
		const response = await client.POST('/publications/{id}/failure-dismissal', {
			params: { path: { id: publication.id } }
		});
		if (response.error) {
			showToast(response.error.detail || m.activity_dismiss_failed_error(), 'error');
			return;
		}
		refreshPublishViews(publication.workspace_id);
		showToast(m.activity_dismissed_failed(), 'success', {
			actionLabel: m.common_undo(),
			onAction: () =>
				void client
					.DELETE('/publications/{id}/failure-dismissal', {
						params: { path: { id: publication.id } }
					})
					.then(() => refreshPublishViews(publication.workspace_id))
		});
	}

	const duplicateKeys = new Map<string, string>();
	async function duplicate(publication: Publication) {
		if (busy) return;
		let key = duplicateKeys.get(publication.id);
		if (!key) {
			key = crypto.randomUUID();
			duplicateKeys.set(publication.id, key);
		}
		busy = `duplicate:${publication.id}`;
		try {
			const outcome = await duplicatePublicationAsDraft(publication, { idempotencyKey: key });
			if (outcome.status === 'failed') showToast(outcome.message, 'error');
			if (outcome.status === 'created') {
				duplicateKeys.delete(publication.id);
				refreshPublishViews(publication.workspace_id);
				showToast(m.publication_draft_created(), 'success', {
					actionLabel: m.common_open_draft(),
					onAction: () => void openComposerDialog(postHref(outcome.draft))
				});
			}
		} finally {
			busy = '';
		}
	}

	let deleteTarget = $state.raw<Publication | null>(null);
	let deleteDialogOpen = $state(false);
	const deleteKind = $derived(deleteTarget ? publicationDeleteKind(deleteTarget, canEdit) : null);
	function requestDelete(event: MouseEvent, publication: Publication) {
		deleteTarget = publication;
		void requestDestructiveAction(
			{ shiftKey: event.shiftKey && publication.status === 'draft' },
			() => (deleteDialogOpen = true),
			deletePost
		);
	}
	async function deletePost(): Promise<DestructiveActionOutcome> {
		const target = deleteTarget;
		if (!target) return { ok: false };
		const kind = publicationDeleteKind(target, canEdit);
		try {
			await createComposerPublicationClient(target.workspace_id).delete(target.id, target.revision);
		} catch (cause) {
			return { ok: false, message: toUserMessage(cause, m.day_posts_delete_failed()) };
		}
		refreshPublishViews(target.workspace_id);
		deleteTarget = null;
		return {
			ok: true,
			successMessage: kind === 'remove' ? m.publication_remove_success() : m.common_post_deleted()
		};
	}

	let planDialogOpen = $state(false);
	let draftToPlan = $state.raw<PlannableDraft | null>(null);
	function planDraft(publication: Publication) {
		draftToPlan = {
			id: publication.id,
			workspaceId: publication.workspace_id,
			revision: publication.revision,
			title: publication.title.trim() || m.common_untitled_post(),
			scheduledAt: publication.scheduled_at ?? ''
		};
		planDialogOpen = true;
	}

	// A sent destination can also be deleted from its network (#108).
	let networkTarget = $state.raw<{ publication: Publication; rendition: Rendition } | null>(null);
	let networkDialogOpen = $state(false);
	function requestNetworkDelete(publication: Publication, rendition: Rendition) {
		networkTarget = { publication, rendition };
		networkDialogOpen = true;
	}
	function menuEntries(publication: Publication, rendition?: Rendition) {
		const entries = publicationEntries(publication);
		if (!rendition || !canEdit || publication.status !== 'published') return entries;
		return withNetworkDeleteEntry(
			entries,
			networkDeleteMenuEntry(rendition, () => requestNetworkDelete(publication, rendition))
		);
	}
	function publicationEntries(publication: Publication) {
		return publicationMenuEntries(publication, {
			canEdit,
			onOpen: () =>
				void (editableInComposer(publication) ? openComposerDialog : goto)(postHref(publication)),
			onDuplicate: () => void duplicate(publication),
			duplicating: busy === `duplicate:${publication.id}`,
			onCopyLink: () => void copyPublicationLink(publication),
			onDelete: (event) => requestDelete(event, publication),
			extra: canEdit
				? [
						{
							kind: 'item',
							id: 'tags',
							label: m.common_tags(),
							icon: 'tag',
							run: () => {
								taggingId = publication.id;
								tagsOpen = true;
							}
						}
					]
				: []
		});
	}
	function menuLabel(publication: Publication) {
		const title = postText(publication) || m.common_untitled_post();
		return m.publication_menu_actions_for({
			title: title.length > 40 ? `${title.slice(0, 40).trim()}…` : title
		});
	}
</script>

{#snippet menu(publication: Publication, rendition?: Rendition)}
	<ObjectActionsMenu
		label={menuLabel(publication)}
		entries={menuEntries(publication, rendition)}
		class="shrink-0 [@media(pointer:coarse)]:size-11"
	/>
{/snippet}

{#snippet networkNote(rendition: Rendition, presence: ReturnType<typeof networkPresence>)}
	{@const network = getPlatformName(rendition.platform)}
	{@const at = rendition.network_deletion?.at}
	{#if presence === 'deleting'}
		<span class="inline-flex items-center gap-1" data-testid="network-presence"
			><ProtectedIcon
				icon="loading"
				class="size-3.5 animate-spin motion-reduce:animate-none"
			/>{m.postmovo_deleting_from_network({ network })}</span
		>
	{:else if presence === 'deleted'}
		<span class="font-medium text-foreground" data-testid="network-presence"
			>{at
				? m.postmovo_deleted_from_network_at({ network, time: formatDateTime(at) })
				: m.postmovo_deleted_from_network({ network })}</span
		>
	{:else if presence === 'gone'}
		<span class="font-medium text-foreground" data-testid="network-presence"
			>{m.postmovo_gone_from_network({ network, date: formatDay(at) })}</span
		>
	{/if}
{/snippet}

{#snippet createdWithNote(publication: Publication)}
	{@const app = createdWith(publication)}
	{#if app}
		<span class="inline-flex items-center gap-1 font-medium text-primary">
			<ThemeIcon role="idea" class="size-3.5" />{m.postmovo_publish_created_with({ app })}
		</span>
	{/if}
{/snippet}

{#snippet loadMore(query: BucketQuery)}
	{#if query.hasNextPage}
		<div class="flex justify-center pt-2">
			<Button
				variant="outline"
				size="sm"
				disabled={query.isFetchingNextPage}
				onclick={() => void query.fetchNextPage()}>{m.common_load_more()}</Button
			>
		</div>
	{/if}
{/snippet}

{#snippet moreUndated()}
	{@render loadMore(draftQuery)}
{/snippet}

{#snippet slotRow(slot: QueueSlot)}
	{@const account = accountByID.get(slot.accountId)}
	{@const name = channelName(account)}
	<a
		href={resolveAppPath(newPostHref(slot, timeZone))}
		onclick={startSlotPost}
		class="group flex min-h-11 items-center gap-2 rounded-xl border border-dashed px-3 text-sm text-muted-foreground transition-colors hover:border-primary/50 hover:bg-primary/5 hover:text-primary focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
		aria-label={m.postmovo_publish_new_at({ time: formatTime(slot.at), channel: name })}
		data-testid="publish-free-slot"
	>
		{#if account && !channel}
			<SocialAccountAvatar
				{name}
				platform={account.platform}
				avatarUrl={account.account_avatar_url}
				size="sm"
				class="shrink-0"
			/>
			<span class="min-w-0 truncate text-foreground/80">{name}</span>
		{/if}
		<span
			class={['flex shrink-0 items-center gap-1 font-medium', account && !channel && 'ms-auto']}
		>
			<ThemeIcon role="add" class="size-4" />{m.sidebar_new()}
		</span>
	</a>
{/snippet}

{#snippet calendarActions(item: CalendarPost, close: () => void)}
	{@const postURL = item.rendition.external_url || item.rendition.delivery?.external_url}
	{#if item.status === 'queued' && canEdit}
		<Button size="sm" href={postHref(item.publication)} data-composer-modal onclick={close}
			><ThemeIcon role="edit" class="size-4" />{m.common_edit()}</Button
		>
		<Button
			variant="outline"
			size="sm"
			disabled={busy !== ''}
			onclick={() => {
				close();
				void shareNow(item.publication);
			}}><ThemeIcon role="send" class="size-4" />{m.postmovo_publish_share_now()}</Button
		>
	{:else if item.status === 'draft' && canEdit}
		<Button size="sm" href={postHref(item.publication)} data-composer-modal onclick={close}
			><ThemeIcon role="edit" class="size-4" />{m.common_edit()}</Button
		>
		<Button
			variant="outline"
			size="sm"
			disabled={busy !== ''}
			onclick={() => {
				close();
				void queueDraft(item.publication);
			}}><ThemeIcon role="time" class="size-4" />{m.postmovo_publish_add_to_queue()}</Button
		>
	{:else if item.status === 'published'}
		{#if postURL && !offNetwork(item.rendition)}
			<Button variant="outline" size="sm" href={postURL} target="_blank" rel="noopener noreferrer"
				><ThemeIcon role="external-link" class="size-4" />{m.publication_view_on_platform({
					platform: getPlatformName(item.rendition.platform)
				})}</Button
			>
		{/if}
		{#if canEdit}
			<Button
				variant="outline"
				size="sm"
				disabled={busy !== ''}
				onclick={() => {
					close();
					void duplicate(item.publication);
				}}><ThemeIcon role="copy" class="size-4" />{m.common_duplicate()}</Button
			>
		{/if}
	{:else if item.status === 'failed' && canEdit}
		{#if needsEdit(item.rendition)}
			<Button size="sm" onclick={() => void editAndRetry(item.publication)}
				>{m.publication_delivery_edit_retry()}</Button
			>
		{:else}
			<Button
				size="sm"
				disabled={busy !== ''}
				onclick={() => {
					close();
					void retry(item.publication, item.rendition);
				}}>{m.publication_delivery_retry()}</Button
			>
		{/if}
		{#if canConnect && needsReconnectByID(item.rendition.social_account_id)}
			<Button
				variant="outline"
				size="sm"
				onclick={() => {
					close();
					void reconnect(item.rendition.social_account_id);
				}}>{m.postmovo_publish_reconnect_channel()}</Button
			>
		{/if}
	{/if}
	<span class="ms-auto"></span>
	{@render menu(item.publication, item.rendition)}
{/snippet}

{#snippet channelAvatar()}
	{#if channelAccount}
		<SocialAccountAvatar
			name={channelName(channelAccount)}
			platform={channelAccount.platform}
			avatarUrl={channelAccount.account_avatar_url}
			size="lg"
		/>
	{/if}
{/snippet}

{#snippet channelSettings()}
	<a
		href={resolveAppPath(`/channels/${encodeURIComponent(channel)}`)}
		class="inline-flex size-8 shrink-0 items-center justify-center rounded-md text-muted-foreground hover:bg-muted hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none [@media(pointer:coarse)]:size-11"
		aria-label={m.postmovo_sidebar_channel_settings()}
		title={m.postmovo_sidebar_channel_settings()}
		data-testid="publish-channel-schedule"
	>
		<ThemeIcon role="settings" class="size-4" />
	</a>
{/snippet}

{#snippet titleTools()}
	<SaveViewButton channelName={channelAccount ? channelName(channelAccount) : ''} />
	{#if channelAccount && canEdit}{@render channelSettings()}{/if}
{/snippet}

{#snippet channelGoal()}
	<ChannelGoal
		{workspaceId}
		{channel}
		{timeZone}
		weekStartsOn={workspaceCtx.weekStartsOn}
		{canEdit}
	/>
{/snippet}

{#snippet queueView()}
	{#if channel && pausedChannels.has(channel)}
		<div class="mb-4" data-testid="publish-queue-paused">
			<InlineNotice tone="warning">
				<p>
					<span class="font-medium">{m.postmovo_queue_paused_bar()}</span>
					{m.postmovo_queue_paused_bar_hint()}
				</p>
				{#snippet actions()}
					{#if canEdit}
						<Button
							variant="outline"
							size="sm"
							disabled={resuming}
							onclick={() => void resumeChannel()}
						>
							<ProtectedIcon icon="play" class="size-4" />{m.video_editor_queue_resume()}
						</Button>
					{/if}
				{/snippet}
			</InlineNotice>
		</div>
	{/if}
	{#if days.length === 0}
		<EmptyState
			themeIconRole="calendar"
			title={m.activity_empty_scheduled_title()}
			description={canEdit && slotsQuery.isSuccess
				? m.postmovo_publish_queue_empty_slots()
				: undefined}
			actionLabel={canEdit ? m.common_new_post() : undefined}
			onAction={canEdit ? newPost : undefined}
			variant="muted"
		/>
	{:else}
		<div class="flex flex-col gap-6" data-testid="publish-queue">
			{#each queue.days as day (day.day)}
				<section aria-labelledby={`publish-day-${day.day}`}>
					<h2 id={`publish-day-${day.day}`} class="mb-2 text-sm font-semibold">
						{dayLabel(day.day)}
					</h2>
					<ol class="flex flex-col gap-2">
						{#each day.entries as entry (entry.key)}
							<li class="grid grid-cols-[4.5rem_minmax(0,1fr)] items-start gap-3">
								<time datetime={entry.at} class="pt-3 text-xs text-muted-foreground tabular-nums"
									>{formatTime(entry.at)}</time
								>
								{#if entry.kind === 'slot'}
									{@render slotRow(entry)}
								{:else}
									{@const account = accountByID.get(entry.rendition.social_account_id)}
									{@const others = alsoOn(entry.publication, entry.rendition)}
									{@const destinations = (entry.publication.renditions ?? []).filter(
										(rendition) => rendition.status === 'scheduled'
									).length}
									<PostCard
										publication={entry.publication}
										tags={tagsFor(postTags.get(entry.publication.id), tagList)}
										rendition={entry.rendition}
										channel={account}
										channelName={renditionChannelName(entry.rendition)}
										href={postHref(entry.publication)}
										editable={canEdit}
										tone={account && channelNeedsReconnect(account) ? 'warning' : 'default'}
									>
										{#snippet meta()}
											{#if pausedChannels.has(entry.rendition.social_account_id)}
												<span
													class="inline-flex items-center gap-1 font-medium text-warning-foreground"
												>
													<ProtectedIcon
														icon="pause"
														class="size-3.5"
													/>{m.postmovo_queue_paused_chip()}
												</span>
											{/if}
											{#if account && channelNeedsReconnect(account)}
												<span class="inline-flex items-center gap-1 font-medium text-destructive">
													<ThemeIcon
														role="unlink"
														class="size-3.5"
													/>{m.postmovo_publish_reconnect_warning()}
												</span>
											{/if}
											{@render createdWithNote(entry.publication)}
											{#if others}<span class="min-w-0 truncate"
													>{m.postmovo_publish_also_on({ channels: others })}</span
												>{/if}
										{/snippet}
										{#snippet actions()}
											{#if canEdit}
												<Button
													variant="outline"
													size="sm"
													href={postHref(entry.publication)}
													data-composer-modal
													><ThemeIcon role="edit" class="size-4" />{m.common_edit()}</Button
												>
												<Button
													variant="outline"
													size="sm"
													disabled={busy !== ''}
													onclick={() => void shareNow(entry.publication)}
													><ThemeIcon role="send" class="size-4" />{destinations > 1
														? m.postmovo_publish_share_all_now({ count: destinations })
														: m.postmovo_publish_share_now()}</Button
												>
											{/if}
											{@render menu(entry.publication)}
										{/snippet}
									</PostCard>
								{/if}
							</li>
						{/each}
					</ol>
				</section>
			{/each}
		</div>
		{@render loadMore(scheduledQuery)}
	{/if}
	{#if canEdit && (queue.hidden > 0 || slotDays < slotWindowMax)}
		<div class="flex ps-[5.25rem] pt-4">
			<Button
				variant="ghost"
				size="sm"
				disabled={slotsQuery.isFetching}
				onclick={moreTimes}
				data-testid="publish-more-times"
				><ThemeIcon role="add" class="size-4" />{m.postmovo_publish_more_times()}</Button
			>
		</div>
	{/if}
{/snippet}

{#snippet draftsView()}
	{#if listedDrafts.length === 0 && tab === 'approvals'}
		<EmptyState
			themeIconRole="check"
			title={m.postmovo_publish_approvals_empty()}
			description={m.postmovo_publish_approvals_empty_hint()}
			variant="muted"
		/>
	{:else if listedDrafts.length === 0}
		<EmptyState
			themeIconRole="file"
			title={m.activity_empty_drafts_title()}
			actionLabel={canEdit ? m.common_new_post() : undefined}
			onAction={canEdit ? newPost : undefined}
			variant="muted"
		/>
	{:else}
		<div class="flex flex-col gap-3" data-testid="publish-drafts">
			{#each listedDrafts as publication (publication.id)}
				{@const destinations = publication.renditions ?? []}
				{@const first = destinations.find(inChannel) ?? destinations[0]}
				<PostCard
					{publication}
					tags={tagsFor(postTags.get(publication.id), tagList)}
					rendition={first}
					channel={first ? accountByID.get(first.social_account_id) : undefined}
					channelName={first ? renditionChannelName(first) : m.common_untitled_post()}
					href={postHref(publication)}
					editable={canEdit}
				>
					{#snippet meta()}
						{@render createdWithNote(publication)}
						<time datetime={publication.updated_at}>{formatDateTime(publication.updated_at)}</time>
						{#if destinations.length > 1}<span
								>{m.postmovo_publish_more_channels({ count: destinations.length - 1 })}</span
							>{/if}
					{/snippet}
					{#snippet actions()}
						{#if canEdit}
							<Button variant="outline" size="sm" href={postHref(publication)} data-composer-modal
								><ThemeIcon role="edit" class="size-4" />{m.common_edit()}</Button
							>
							{#if settingsLoaded && publication.status === 'draft'}
								<Button variant="outline" size="sm" onclick={() => planDraft(publication)}
									>{m.compose_schedule()}</Button
								>
							{/if}
							{#if destinations.length > 0}
								<Button
									size="sm"
									disabled={busy !== ''}
									onclick={() => void queueDraft(publication)}
									>{m.postmovo_publish_add_to_queue()}</Button
								>
							{/if}
						{/if}
						{@render menu(publication)}
					{/snippet}
				</PostCard>
			{/each}
		</div>
		{@render loadMore(draftQuery)}
	{/if}
{/snippet}

{#snippet failedCard(publication: Publication, rendition: Rendition)}
	{@const recovery = deliveryRecoveryAction(rendition.delivery, rendition.status)}
	{@const platform = renditionChannelName(rendition)}
	<PostCard
		{publication}
		tags={tagsFor(postTags.get(publication.id), tagList)}
		{rendition}
		channel={accountByID.get(rendition.social_account_id)}
		channelName={platform}
		href={postHref(publication)}
		tone="error"
	>
		{#snippet meta()}
			{#if recovery === 'reconcile'}
				<span class="font-medium text-foreground"
					>{m.postmovo_publish_checking({ platform: rendition.platform })}</span
				>
				<span>{m.postmovo_publish_checking_hint({ platform: rendition.platform })}</span>
			{:else}
				<span class="font-medium text-destructive"
					>{m.postmovo_publish_failed_at({
						time: formatDateTime(publication.actual_run_at || renditionTime(publication, rendition))
					})}</span
				>
				{#if rendition.error_message}<span class="text-foreground">{rendition.error_message}</span
					>{/if}
			{/if}
			{@render createdWithNote(publication)}
		{/snippet}
		{#snippet actions()}
			{#if canEdit}
				{#if recovery === 'manual_resolution' && canConnect}
					<Button
						variant="outline"
						size="sm"
						onclick={() => void reconnect(rendition.social_account_id)}
						>{m.postmovo_publish_reconnect_channel()}</Button
					>
				{/if}
				{#if recovery === 'retry' && needsEdit(rendition)}
					<Button size="sm" onclick={() => void editAndRetry(publication)}
						>{m.publication_delivery_edit_retry()}</Button
					>
				{:else if recovery === 'retry' || recovery === 'manual_resolution'}
					<!-- After a reconnect the same post can go out again (#50). -->
					<Button
						size="sm"
						disabled={busy !== ''}
						onclick={() => void retry(publication, rendition)}
						>{m.publication_delivery_retry()}</Button
					>
				{/if}
				<Button variant="ghost" size="sm" onclick={() => void dismissFailure(publication)}
					>{m.common_dismiss()}</Button
				>
			{/if}
			{@render menu(publication)}
		{/snippet}
	</PostCard>
{/snippet}

{#snippet sentView()}
	{#if failedCards.length > 0}
		<section aria-labelledby="publish-needs-attention" class="mb-8">
			<h2 id="publish-needs-attention" class="mb-2 text-sm font-semibold">
				{m.common_needs_attention()}
			</h2>
			<div class="flex flex-col gap-3" data-testid="publish-needs-attention">
				{#each failedCards as card (card.rendition.id)}
					{@render failedCard(card.publication, card.rendition)}
				{/each}
			</div>
			{@render loadMore(failedQuery)}
		</section>
	{/if}
	<section aria-labelledby="publish-sent">
		<h2 id="publish-sent" class={failedCards.length > 0 ? 'mb-2 text-sm font-semibold' : 'sr-only'}>
			{m.messages_sent_status()}
		</h2>
		{#if sentCards.length === 0}
			<EmptyState
				themeIconRole="file"
				title={m.activity_empty_published_title()}
				variant="muted"
				headingLevel={3}
			/>
		{:else}
			<div class="flex flex-col gap-3" data-testid="publish-sent-list">
				{#each sentDays as group (group.day)}
					{#if group.day}
						<h3 class="mt-3 text-sm font-semibold first:mt-0">{dayLabel(group.day)}</h3>
					{/if}
					{#each group.cards as card (card.rendition.id)}
						{@const presence = networkPresence(card.rendition)}
						{@const gone = offNetwork(card.rendition)}
						<PostCard
							tone={gone ? 'muted' : 'default'}
							publication={card.publication}
							tags={tagsFor(postTags.get(card.publication.id), tagList)}
							rendition={card.rendition}
							channel={accountByID.get(card.rendition.social_account_id)}
							channelName={renditionChannelName(card.rendition)}
							href={postHref(card.publication)}
						>
							{#snippet stats()}
								{#if !gone}
									<!-- Every sent post shows its numbers; dashes until Insights has them. -->
									{@const numbers =
										sentNumbers.get(card.rendition.id) ?? (numbersQuery.isSuccess ? {} : undefined)}
									{#if numbers}
										<PostStats {numbers}>
											{#snippet end()}
												<Button
													variant="ghost"
													size="icon-sm"
													href={resolveAppPath(
														`/insights?channel=${encodeURIComponent(card.rendition.social_account_id)}`
													)}
													aria-label={m.postmovo_post_insights()}
													title={m.postmovo_post_insights()}
													><ThemeIcon role="analytics" class="size-4" /></Button
												>
											{/snippet}
										</PostStats>
									{/if}
								{/if}
							{/snippet}
							{#snippet meta()}
								<span
									>{m.postmovo_publish_published_at({
										time: formatDateTime(
											card.publication.actual_run_at ||
												renditionTime(card.publication, card.rendition)
										)
									})}</span
								>
								{@render createdWithNote(card.publication)}
								{@render networkNote(card.rendition, presence)}
							{/snippet}
							{#snippet actions()}
								{@const postURL =
									card.rendition.external_url || card.rendition.delivery?.external_url}
								{#if postURL && !gone}
									<Button
										variant="outline"
										size="sm"
										href={postURL}
										target="_blank"
										rel="noopener noreferrer"
										><ThemeIcon
											role="external-link"
											class="size-4"
										/>{m.publication_view_on_platform({
											platform: getPlatformName(card.rendition.platform)
										})}</Button
									>
								{/if}
								{#if canEdit}
									<Button
										variant="outline"
										size="sm"
										disabled={busy !== ''}
										onclick={() => void duplicate(card.publication)}>{m.common_duplicate()}</Button
									>
								{/if}
								{@render menu(card.publication, card.rendition)}
							{/snippet}
						</PostCard>
					{/each}
				{/each}
			</div>
			{@render loadMore(publishedQuery)}
		{/if}
	</section>
{/snippet}

<PageContainer
	title={channelAccount ? channelName(channelAccount) : m.postmovo_nav_publish()}
	themeIconRole="calendar"
	headerActionLayout="inline"
	loading={initialLoading}
	loadingLayout="list"
	leading={channelAccount ? channelAvatar : undefined}
	trailing={titleTools}
	meta={channelAccount ? channelGoal : undefined}
>
	{#snippet actions()}
		<PublishViewSwitch {view} />
		{#if canEdit}
			<Button variant="focal" class="max-md:hidden" onclick={newPost}>
				<ThemeIcon role="add" class="size-4" />{m.common_new_post()}
			</Button>
		{/if}
	{/snippet}
	{#snippet navigation()}
		<div class="flex flex-col gap-3">
			<div hidden={view === 'calendar'}>
				<nav aria-label={m.postmovo_nav_publish()} class="flex items-center gap-1 border-b">
					{#each tabs as item (item.id)}
						<a
							href={tabHref(item.id)}
							aria-current={view === 'list' && tab === item.id ? 'page' : undefined}
							class={[
								'-mb-px inline-flex min-h-11 items-center gap-1.5 border-b-2 px-3 text-sm font-medium transition-colors focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none',
								view === 'list' && tab === item.id
									? 'border-primary text-foreground'
									: 'border-transparent text-muted-foreground hover:text-foreground'
							]}
							data-testid={`publish-tab-${item.id}`}
						>
							{item.label()}
							{#if item.id === 'approvals' && approvalsLocked}
								<span
									class="grid size-5 place-items-center rounded-md bg-primary/10 text-primary"
									title={m.postmovo_plan_x_paid()}
								>
									<Zap class="size-3" aria-hidden="true" />
								</span>
							{:else}
								<span
									class="rounded-full bg-muted px-1.5 text-xs text-muted-foreground tabular-nums"
									>{tabCounts[item.id]}</span
								>
							{/if}
						</a>
					{/each}
				</nav>
			</div>
			<div class="flex flex-wrap items-center gap-2">
				<ChannelFilter
					{accounts}
					selected={channels}
					channelName={(account) => channelName(account)}
					onchange={selectChannels}
				/>
				<TagFilter tags={tagList} selected={tagFilter} onchange={selectTags} />
				<Input
					type="search"
					bind:value={search}
					placeholder={m.common_search_posts()}
					aria-label={m.common_search_posts()}
					class="h-8 w-full sm:w-56"
					data-testid="publish-search"
				/>
				{#if canEdit}
					<a
						href={resolveAppPath('/settings?tab=general')}
						class="inline-flex min-h-9 items-center gap-1 rounded-md px-1 text-xs text-muted-foreground hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none [@media(pointer:coarse)]:min-h-11"
						title={m.postmovo_publish_change_time_zone()}
					>
						<ThemeIcon role="time" class="size-3.5" />{m.postmovo_publish_time_zone({
							zone: zoneName
						})}
					</a>
				{:else}
					<span class="inline-flex items-center gap-1 text-xs text-muted-foreground">
						<ThemeIcon role="time" class="size-3.5" />{m.postmovo_publish_time_zone({
							zone: zoneName
						})}
					</span>
				{/if}
			</div>
		</div>
	{/snippet}

	{#if disconnected.length > 0}
		<div class="mb-4 flex flex-col gap-2" data-testid="publish-lost-access">
			{#each disconnected as account (account.id)}
				<InlineNotice
					tone="error"
					message={m.postmovo_publish_reconnect_banner({ channel: channelName(account) })}
				>
					{#snippet actions()}
						{#if canConnect}
							<Button variant="focal" size="sm" onclick={() => void reconnect(account.id)}
								><ThemeIcon role="refresh" class="size-4" />{m.postmovo_channel_refresh()}</Button
							>
						{/if}
					{/snippet}
				</InlineNotice>
			{/each}
		</div>
	{/if}
	{#if loadError}
		<InlineNotice tone="error" message={loadError}>
			{#snippet actions()}
				<Button variant="outline" size="sm" onclick={() => void activeQuery.refetch()}
					>{m.common_refresh()}</Button
				>
			{/snippet}
		</InlineNotice>
	{/if}
	{#if view === 'calendar'}
		<PublishCalendar
			{workspaceId}
			{timeZone}
			weekStartsOn={workspaceCtx.weekStartsOn}
			{channel}
			{channels}
			matches={tagged}
			tagsOf={(publication) => tagsFor(postTags.get(publication.id), tagList)}
			{canEdit}
			{accountByID}
			{channelName}
			{formatTime}
			onNewPost={startSlotPost}
			postActions={calendarActions}
			undated={undatedDrafts}
			draftHref={postHref}
			onPlanDraft={planDraft}
			undatedFooter={moreUndated}
		/>
	{:else if tab === 'queue'}
		{@render queueView()}
	{:else if tab === 'approvals' && approvalsLocked}
		<PaidFeatureNotice
			title={m.postmovo_paid_approvals_title()}
			body={m.postmovo_paid_approvals_body()}
			trialAvailable={plan.trialAvailable}
			canManage={plan.canManage}
		/>
	{:else if tab === 'drafts' || tab === 'approvals'}
		{@render draftsView()}
	{:else}
		{@render sentView()}
	{/if}
</PageContainer>

{#if ConnectDialog}
	<ConnectDialog
		bind:open={reconnectOpen}
		platform={reconnectPlatform}
		onConnected={() => ui.refreshWorkspaceSetup()}
	/>
{/if}

<PostTagsDialog
	bind:open={tagsOpen}
	{workspaceId}
	publicationId={taggingId}
	tags={tagList}
	tagIds={postTags.get(taggingId) ?? []}
/>

<PlanDraftDialog bind:open={planDialogOpen} draft={draftToPlan} {timeZone} />

<NetworkDeleteDialog
	bind:open={networkDialogOpen}
	publication={networkTarget?.publication ?? null}
	rendition={networkTarget?.rendition ?? null}
	channelName={networkTarget ? renditionChannelName(networkTarget.rendition) : ''}
	when={networkTarget
		? formatDateTime(
				networkTarget.publication.actual_run_at ||
					renditionTime(networkTarget.publication, networkTarget.rendition)
			)
		: ''}
	onDeleted={() => networkTarget && refreshPublishViews(networkTarget.publication.workspace_id)}
	onReconnect={canConnect && networkTarget
		? () => networkTarget && void reconnect(networkTarget.rendition.social_account_id)
		: undefined}
/>

<DestructiveConfirmDialog
	bind:open={deleteDialogOpen}
	title={deleteKind === 'remove' ? m.common_remove_from_openpost() : m.day_posts_delete_confirm()}
	description={deleteKind === 'remove'
		? m.publication_remove_description()
		: m.day_posts_delete_body()}
	confirmLabel={deleteKind === 'remove' ? m.common_remove_from_openpost() : undefined}
	onConfirm={deletePost}
/>
