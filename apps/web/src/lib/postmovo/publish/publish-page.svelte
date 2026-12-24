<script lang="ts">
	// PostMovo fork: the Posts page. Buffer's Queue, Drafts, Approvals and Sent
	// tabs over upstream's publication lists, shown as a
	// grid of cards, a table with each post's numbers, or the calendar, under
	// one toolbar of filters. A click on a post opens its details in a drawer.
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { onDestroy } from 'svelte';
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
	import * as Select from '@openpost/ui/components/select';
	import { readLocalStorage } from '#lib/safe-storage.ts';
	import ObjectActionsMenu from '#lib/components/object-actions-menu.svelte';
	import PageContainer from '#lib/components/page-container.svelte';
	import PageTabs from '#lib/components/page-tabs.svelte';
	import SocialAccountAvatar from '#lib/components/social-account-avatar.svelte';
	import PlatformTile from '#lib/postmovo/platform-tile.svelte';
	import PlanDraftDialog from '#lib/calendar/plan-draft-dialog.svelte';
	import type { PlannableDraft } from '#lib/calendar/draft-plan.ts';
	import { createComposerPublicationClient } from '#lib/composer/publication-client.ts';
	import {
		deliveryNeedsEdit,
		deliveryRecoveryAction,
		unsentPart
	} from '#lib/delivery-presentation.ts';
	import type { DestructiveActionOutcome } from '#lib/destructive-action-outcome.ts';
	import { requestDestructiveAction } from '#lib/destructive-action.ts';
	import { toUserMessage } from '#lib/errors.ts';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { timeLocale } from '#lib/postmovo/preferences/personal.svelte.ts';
	import { triesAgain } from '#lib/delivery-outcome.ts';
	import { publicationStatusLabel } from '#lib/publication-status.ts';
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
	import { channelNeedsReconnect, queuePausesQueryOptions } from '#lib/postmovo/shell.ts';
	import { createChannelStanding } from '#lib/postmovo/channels/channel-standing.svelte.ts';
	import { connectDialog } from '#lib/postmovo/channels/connect-dialog.svelte.ts';
	import { reconnectAction, refreshSignedOut } from '#lib/postmovo/channels/reconnect.ts';
	import FirstChannel from '#lib/postmovo/channels/first-channel.svelte';
	import { resumeQueue } from '#lib/postmovo/channels/queue-pause.ts';
	import {
		addToQueue,
		channelFreeSlotsQueryOptions,
		loadWholeQueue,
		refreshPublishViews
	} from './api.ts';
	import { followGoingOut, tellFailed } from './follow-going-out.svelte.ts';
	import { tagAssignmentsQueryOptions, tagsQueryOptions } from '../tags/api.ts';
	import PostTagsDialog from '../tags/post-tags-dialog.svelte';
	import TimeZoneMenu from './time-zone-menu.svelte';
	import { viewTimeZone, viewZoneKey } from './time-zone.ts';
	import PaidFeatureNotice from '../billing/paid-feature-notice.svelte';
	import { serverWords } from '../server-words.ts';
	import { createPlanStanding } from '../billing/plan-standing.svelte.ts';
	import { matchesTags, tagIndex, tagsFor } from '../tags/tags.ts';
	import ChannelGoal from './channel-goal.svelte';
	import SaveViewButton from '#lib/postmovo/views/save-view-button.svelte';
	import VideoApproval from './video-approval.svelte';
	import PostDrawer from './post-drawer.svelte';
	import PostFilterMenu from './post-filter-menu.svelte';
	import PostGridCard from './post-grid-card.svelte';
	import PostTable from './post-table.svelte';
	import {
		inDateRange,
		platformChannels,
		platformsOf,
		postDate,
		postDateRange,
		postLayout,
		postSort,
		awaitsVideoApproval,
		handedOver,
		postedByPerson,
		postTone,
		sortPosts,
		tabDate,
		tabDestinations,
		type PostRow,
		type PostSort
	} from './post-views.ts';
	import { plainWords } from '../composer/option-labels.ts';
	import NetworkDeleteDialog from './network-delete-dialog.svelte';
	import {
		networkDeleteMenuEntry,
		networkPresence,
		offNetworkStatus,
		withNetworkDeleteEntry
	} from './network-deletion.ts';
	import { numberKeys, numbersByRendition, reportedKeys, sumNumbers } from './post-numbers.ts';
	import { openComposerDialog } from '#lib/postmovo/composer/composer-modal.ts';
	import { getPlatformName } from '#lib/utils.ts';
	import { isConfinedApprover } from '#lib/app-navigation.ts';
	import { analyticsQueryAPI } from '#lib/query/analytics.ts';
	import PublishCalendar from './publish-calendar.svelte';
	import type { CalendarGroup } from './calendar.ts';
	import PublishViewSwitch from './publish-view-switch.svelte';
	import { channelSelection, channelSelectionParams } from './channel-filter.ts';
	import { channelName, renditionChannel } from './channel-name.ts';
	import { inChannels } from './calendar.ts';
	import { postMatchesSearch, searchWords } from './post-search.ts';
	import { postName, shortName } from './post-title.ts';
	import ListSearch from '#lib/components/list-search.svelte';
	import {
		createdWith,
		dayInZone,
		newPostHref,
		awaitsApproval,
		publishTabFromURL,
		freeTimesOf,
		queueDays,
		renditionSentTime,
		type Publication,
		type PublishTab,
		type FreeTime,
		type Rendition
	} from './queue.ts';

	const dayMs = 86_400_000;
	const slotWindowStep = 7;
	const slotWindowMax = 42;

	let { view = 'list' }: { view?: 'list' | 'calendar' } = $props();

	const workspace = $derived(workspaceCtx.currentWorkspace);
	const workspaceId = $derived(workspace?.id ?? '');
	const canEdit = $derived(Boolean(workspace?.can_edit));
	// An approver limited to reviews may read the posts shown to them and nothing
	// else of the workspace: no channels, tags, numbers or plan.
	const confined = $derived(isConfinedApprover(workspace));
	const openWorkspaceId = $derived(confined ? '' : workspaceId);
	const settingsLoaded = $derived(workspaceCtx.settingsWorkspaceID === workspaceId);
	const workspaceZone = $derived(settingsLoaded ? workspaceCtx.settings.timezone || 'UTC' : 'UTC');
	// Buffer's time zone menu: view the queue and calendar in another zone on
	// this device. Schedules stay in the workspace's zone.
	const zoneKey = $derived(viewZoneKey(workspaceId));
	let zoneChoice = $derived(localStorage.getItem(zoneKey));
	const timeZone = $derived(viewTimeZone(zoneChoice, workspaceZone));
	function chooseZone(zone: string) {
		if (zone === workspaceZone) localStorage.removeItem(zoneKey);
		else localStorage.setItem(zoneKey, zone);
		zoneChoice = zone === workspaceZone ? null : zone;
	}
	const tab = $derived(publishTabFromURL(page.url));
	const channel = $derived(page.url.searchParams.get('channel') ?? '');
	// The grid or the table, as the URL says or as last used in this workspace.
	const layoutKey = $derived(`postmovo.publish.layout.${workspaceId}`);
	const layout = $derived(postLayout(page.url, readLocalStorage(layoutKey)));
	const sort = $derived(postSort(page.url, tab));
	const platform = $derived(page.url.searchParams.get('platform') ?? '');
	const source = $derived(page.url.searchParams.get('source') ?? '');
	const range = $derived(postDateRange(page.url));

	// Free slots are read for the next week; the queue suggests the next
	// `slotStep` open times, more per "More recommended times", reading further
	// weeks once those run out.
	const slotStep = 4;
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

	const accountsQuery = createQuery(() => ({
		...workspaceAccountsQueryOptions(queryAPI, workspaceId),
		enabled: openWorkspaceId !== ''
	}));
	const accounts = $derived<SocialAccount[]>(accountsQuery.data ?? []);
	const standing = createChannelStanding(() => openWorkspaceId);
	const accountByID = $derived(new Map(accounts.map((account) => [account.id, account])));
	// The channels the filter menu keeps; null keeps every channel. A platform
	// choice narrows them to that platform's channels.
	const pickedChannels = $derived(channelSelection(page.url));
	const channels = $derived(platformChannels(accounts, platform, pickedChannels));
	const platforms = $derived(platformsOf(accounts));
	const channelOf = (rendition: Rendition) =>
		renditionChannel(rendition, accountByID.get(rendition.social_account_id));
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
	const draftQuery = bucketQuery('draft', 100);
	const publishedQuery = bucketQuery('published', 40);
	const failedQuery = bucketQuery('failed', 40);
	const slotsQuery = createQuery(() => ({
		...channelFreeSlotsQueryOptions(workspaceId, slotsFrom, slotsTo),
		enabled: Boolean(workspaceId) && canEdit && view === 'list' && tab === 'queue'
	}));
	const buckets = [scheduledQuery, draftQuery, publishedQuery, failedQuery];
	type BucketQuery = typeof scheduledQuery;
	// The server lists posts by when they were made; the queue reads by when they
	// go out, so it needs them all before the soonest is sure to be first.
	$effect(() => loadWholeQueue(scheduledQuery));
	// Approvals, the calendar's "No date" list and the filters look through all drafts.
	$effect(() => loadWholeQueue(draftQuery));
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
	followGoingOut(
		() => [...items(scheduledQuery), ...items(failedQuery)],
		(publication, failed) => {
			refreshPublishViews(publication.workspace_id);
			refreshSignedOut(publication.workspace_id, publication.renditions ?? []);
			if (failed && !(drawerOpen && drawerPost?.id === publication.id))
				tellFailed(publication, () => openPost(publication));
		}
	);

	// PostMovo: Buffer's Pause queue.
	const pausesQuery = createQuery(() => queuePausesQueryOptions(openWorkspaceId));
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
	const tagsQuery = createQuery(() => tagsQueryOptions(openWorkspaceId));
	const tagAssignments = createQuery(() => tagAssignmentsQueryOptions(openWorkspaceId));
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
	// Filters on the post itself: its tags, its words and where it was made.
	// The calendar uses these; the grid and table also keep to a date range.
	const narrowed = $derived(Boolean(tagFilter.length || words.length || source));
	const filtering = $derived(Boolean(channels || narrowed || range));
	// A channel's own page is not a filter; what the person added on top of it is.
	const filtered = $derived(Boolean((channels && !channelAccount) || narrowed || range));
	const matchesPost = (publication: Publication) =>
		matchesTags(postTags.get(publication.id), tagFilter) &&
		postMatchesSearch(publication, words) &&
		(!source || publication.creation_source === source);
	const tagged = (publication: Publication, list: PublishTab) =>
		matchesPost(publication) &&
		inDateRange(
			tabDate(publication, list, inChannel),
			range,
			new Date(now),
			timeZone,
			workspaceCtx.weekStartsOn
		);
	const inPickedChannels = (publication: Publication, list: PublishTab) =>
		!channels || tabDestinations(publication, list).some(inChannel);
	function selectTags(ids: string[]) {
		setFilterParams({ tags: ids.join(',') });
	}
	let tagsOpen = $state(false);
	let taggingId = $state('');

	// The channels' next free posting times, offered above the queue while no
	// filter narrows the posts.
	const days = $derived(
		queueDays<Rendition, Publication>({
			publications: [],
			// A channel the plan locks cannot be posted to, so it offers no time.
			slots:
				canEdit && !narrowed && !range
					? (slotsQuery.data ?? []).filter((slot) => !plan.locked.has(slot.social_account_id))
					: [],
			timeZone,
			channels
		})
	);
	const openTimes = $derived(freeTimesOf(days));
	const freeTimes = $derived(openTimes.slice(0, slotLimit));
	function moreTimes() {
		slotLimit += slotStep;
		if (openTimes.length - slotLimit < slotStep)
			slotDays = Math.min(slotWindowMax, slotDays + slotWindowStep);
	}
	const queued = $derived(
		items(scheduledQuery).filter(
			(publication) => tagged(publication, 'queue') && inPickedChannels(publication, 'queue')
		)
	);
	const drafts = $derived(
		items(draftQuery).filter(
			(publication) => tagged(publication, 'drafts') && inPickedChannels(publication, 'drafts')
		)
	);
	// Buffer's Approvals tab: drafts sent for approval that are not approved
	// yet. Approval comes with the Team plan, as Buffer's.
	const plan = createPlanStanding(() => openWorkspaceId);
	const approvalsLocked = $derived(plan.enabled && plan.plan !== 'team');
	const waitingApproval = $derived(drafts.filter(awaitsApproval));
	// The tab also holds, on every plan, the YouTube videos an app planned: they
	// go out once a person approved them.
	const waitingVideos = $derived(
		queued.filter((publication) =>
			publication.renditions?.some(
				(rendition) => inChannel(rendition) && awaitsVideoApproval(rendition)
			)
		)
	);
	const approvalsForSale = $derived(approvalsLocked && waitingVideos.length === 0);
	// The calendar's "No date" list: drafts that have no day yet.
	const undatedDrafts = $derived(
		items(draftQuery).filter(
			(publication) =>
				publication.status === 'draft' &&
				!publication.scheduled_at &&
				matchesPost(publication) &&
				inPickedChannels(publication, 'drafts')
		)
	);
	// Sent lists what went out and, ahead of it, what failed on the way.
	const failed = $derived(
		items(failedQuery).filter(
			(publication) =>
				tagged(publication, 'sent') &&
				(publication.renditions ?? []).some(
					(rendition) => rendition.status === 'failed' && inChannel(rendition)
				)
		)
	);
	const sent = $derived.by(() => {
		const failedIds = new Set(failed.map((publication) => publication.id));
		return items(publishedQuery).filter(
			(publication) =>
				!failedIds.has(publication.id) &&
				tagged(publication, 'sent') &&
				(publication.renditions ?? []).some(
					(rendition) => rendition.status === 'published' && inChannel(rendition)
				)
		);
	});
	// Filters look through the posts read so far. Sent reads on until they fill
	// the page or nothing is left; "Load more" asks for as many again.
	const sentStep = 20;
	let sentWanted = $state(sentStep);
	$effect(() => {
		void [workspaceId, page.url.search, search];
		sentWanted = sentStep;
	});
	const sentReading = $derived(
		filtering &&
			view === 'list' &&
			tab === 'sent' &&
			publishedQuery.hasNextPage &&
			!publishedQuery.isFetchNextPageError &&
			sent.length < sentWanted
	);
	$effect(() => {
		if (sentReading && !publishedQuery.isFetching) void publishedQuery.fetchNextPage();
	});
	$effect(() => {
		if (filtering && tab === 'sent') loadWholeQueue(failedQuery);
	});
	// Sent posts show their numbers from Insights, read from the oldest one on
	// the page to today.
	const sentFrom = $derived(
		sent
			.map((publication) => tabDate(publication, 'sent', inChannel))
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
		enabled:
			openWorkspaceId !== '' && view === 'list' && tab === 'sent' && sentFrom !== '' && !sentReading
	}));
	$effect(() => loadWholeQueue(numbersQuery));
	const sentNumbers = $derived(numbersByRendition(numbersQuery.data?.pages ?? []));
	function numbersOf(publication: Publication) {
		return sumNumbers(
			(publication.renditions ?? []).map((rendition) => rendition.id),
			sentNumbers
		);
	}
	// A card keeps the line's place while the numbers are read, and leaves it out
	// for a post no network reported on.
	const numbersReading = $derived(numbersQuery.isPending || numbersQuery.hasNextPage);
	function cardNumbers(publication: Publication) {
		if (tab !== 'sent' || !publication.renditions?.some((item) => item.status === 'published'))
			return undefined;
		const numbers = numbersOf(publication);
		return numbersReading || reportedKeys(numbers, numberKeys).length ? numbers : undefined;
	}

	// One row or card per post, with what its chip and warning lines say. A tab
	// speaks only of the channels it lists and the page shows, a calendar entry of
	// its own; elsewhere the row covers them all.
	function toRow(
		publication: Publication,
		list?: PublishTab,
		entry?: Rendition[]
	): PostRow<Publication> {
		const all = publication.renditions ?? [];
		const own = entry ?? (list ? tabDestinations(publication, list).filter(inChannel) : all);
		const renditions = own.length > 0 ? own : all;
		const split = renditions.length < all.length;
		const seen = new Set<string>();
		const rowChannels = renditions
			.filter((rendition) => {
				if (seen.has(rendition.social_account_id)) return false;
				seen.add(rendition.social_account_id);
				return true;
			})
			.map((rendition) => ({
				id: rendition.social_account_id,
				platform: rendition.platform,
				...channelOf(rendition)
			}));
		const failures = renditions.filter((rendition) => rendition.status === 'failed');
		const failedOne = failures.find((rendition) => !triesAgain(rendition)) ?? failures[0];
		const retrying = Boolean(failedOne && triesAgain(failedOne));
		let state = publication.status;
		if (failedOne) state = retrying ? 'retrying' : 'failed';
		else if (split) {
			const shared = renditions[0]?.status;
			if (
				(shared === 'published' || shared === 'scheduled') &&
				renditions.every((rendition) => rendition.status === shared)
			)
				state = shared;
		}
		const waiting = publication.status === 'draft' && awaitsApproval(publication);
		const queuedHere = state === 'scheduled';
		// Deleted from its network (#108): the post stays in Sent, marked so.
		const off = state === 'published' ? offNetworkStatus(renditions) : '';
		const handed = failedOne ? undefined : renditions.find(handedOver);
		const byPerson = queuedHere && renditions.every(postedByPerson);
		const video = !failedOne && renditions.some(awaitsVideoApproval);
		return {
			publication,
			channels: rowChannels,
			status: waiting
				? publication.review_state === 'changes_requested'
					? m.review_changes_requested()
					: publication.review_state === 'pending'
						? m.review_pending()
						: m.review_needs_review()
				: handed
					? m.postmovo_publish_finish_in({ platform: getPlatformName(handed.platform) })
					: video
						? m.review_pending()
						: byPerson
							? m.postmovo_publish_by_you()
							: off || publicationStatusLabel(state),
			tone: waiting || handed || video ? 'warning' : off ? 'neutral' : postTone(state),
			at: list ? tabDate(publication, list, inChannel) : postDate(publication),
			error: retrying ? '' : serverWords(failedOne?.error_message ?? ''),
			warning: retrying
				? serverWords(failedOne?.error_message ?? '')
				: !queuedHere
					? ''
					: renditions.some((rendition) => needsReconnectByID(rendition.social_account_id))
						? m.postmovo_publish_reconnect_warning()
						: renditions.some((rendition) => pausedChannels.has(rendition.social_account_id))
							? m.postmovo_queue_paused_chip()
							: ''
		};
	}
	const tabPosts = $derived(
		tab === 'queue'
			? sortPosts(queued, sort, (publication) => tabDate(publication, 'queue', inChannel))
			: tab === 'sent'
				? [failed, sent].flatMap((posts) =>
						sortPosts(posts, sort, (publication) => tabDate(publication, 'sent', inChannel))
					)
				: tab === 'approvals'
					? [...sortPosts(waitingVideos, 'oldest'), ...sortPosts(waitingApproval, sort)]
					: sortPosts(drafts, sort)
	);
	const rows = $derived(tabPosts.map((publication) => toRow(publication, tab)));

	// A filtered Sent is counted once all of it is read.
	const tabCounts = $derived<Record<PublishTab, number | null | undefined>>({
		queue: known(scheduledQuery, filtering ? queued.length : total(scheduledQuery)),
		drafts: known(draftQuery, filtering ? drafts.length : total(draftQuery)),
		approvals: known(draftQuery, waitingVideos.length + waitingApproval.length),
		sent: known(
			publishedQuery,
			!filtering ? total(publishedQuery) : publishedQuery.hasNextPage ? undefined : sent.length
		)
	});
	function known(query: BucketQuery, count: number | undefined) {
		return query.isPending ? null : count;
	}
	const tabs: { id: PublishTab; label: () => string }[] = [
		{ id: 'queue', label: m.postmovo_publish_queue },
		{ id: 'drafts', label: m.common_drafts },
		{ id: 'approvals', label: m.postmovo_publish_approvals },
		{ id: 'sent', label: m.messages_sent_status }
	];

	const disconnected = $derived(
		accounts.filter((account) => channelNeedsReconnect(account) && inChannels(channels, account.id))
	);

	const activeQuery = $derived(
		tab === 'queue' ? scheduledQuery : tab === 'sent' ? publishedQuery : draftQuery
	);
	const initialLoading = $derived(
		Boolean(workspaceId) &&
			((!confined && accountsQuery.isPending) ||
				(view === 'list' && activeQuery.isPending) ||
				(tab === 'approvals' && scheduledQuery.isPending) ||
				(standing.none && buckets.some((query) => query.isPending)))
	);
	// Nothing can be planned without a channel, so until something was the page is
	// about connecting the first one; drafts keep their tab. Posts of channels
	// that are gone keep the whole page.
	const newcomer = $derived(
		standing.none && total(scheduledQuery) + total(publishedQuery) + total(failedQuery) === 0
	);
	// Filters and views wait until they are known to be of use.
	const frameQuiet = $derived(newcomer || standing.unknown);
	const tabsShown = $derived(newcomer ? total(draftQuery) > 0 : !frameQuiet && view === 'list');
	const shownTabs = $derived(
		newcomer ? tabs.filter(({ id }) => id === 'queue' || tabCounts[id]) : tabs
	);
	const loadError = $derived(
		view === 'list' && (activeQuery.isError || (tab === 'sent' && failedQuery.isError))
			? m.activity_failed_posts()
			: ''
	);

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
	// A notice about a video that waits opens its details over the list. One that
	// is no longer planned has its own page.
	$effect(() => {
		const id = page.url.searchParams.get('open');
		if (!id || !workspaceId) return;
		const home = page.url.searchParams.get('workspace_id') || workspaceId;
		if (home === workspaceId) {
			const publication = items(scheduledQuery).find((item) => item.id === id);
			if (publication) {
				openPost(publication);
				setFilterParams({ open: '' });
				return;
			}
			if (scheduledQuery.isPending) return;
			if (scheduledQuery.hasNextPage && !scheduledQuery.isFetchNextPageError) return;
		}
		const own = `/publications/${encodeURIComponent(id)}?workspace_id=${encodeURIComponent(home)}`;
		void goto(resolveAppPath(own), { replace: true });
	});
	// Tabs always lead to the list, keeping the workspace and channel.
	function tabPath(target: PublishTab) {
		const params = new URLSearchParams();
		for (const key of [
			'workspace_id',
			'channel',
			'channels',
			'tags',
			'q',
			'platform',
			'source',
			'when'
		]) {
			const value = page.url.searchParams.get(key);
			if (value) params.set(key, value);
		}
		if (target !== 'queue') params.set('tab', target);
		if (page.url.searchParams.get('view')) params.set('view', layout);
		const query = params.toString();
		return query ? `/publications?${query}` : '/publications';
	}
	function setFilterParams(changes: Record<string, string>) {
		const url = new URL(page.url.href);
		for (const [key, value] of Object.entries(changes)) {
			if (value) url.searchParams.set(key, value);
			else url.searchParams.delete(key);
		}
		void goto(url, { replace: true, reset: false });
	}
	const sourceLabels = new Map<string, () => string>([
		['web', m.postmovo_posts_source_web],
		['api', m.postmovo_settings_api],
		['sdk', m.postmovo_apps_sdk],
		['mcp', m.postmovo_posts_source_mcp],
		['cli', m.postmovo_apps_cli],
		['autopost', m.postmovo_posts_source_autopost]
	]);
	function sourceLabel(id: string) {
		return sourceLabels.get(id)?.() ?? plainWords(id);
	}
	// Only the places the loaded posts came from are offered.
	const sources = $derived(
		[
			...new Set(
				[scheduledQuery, draftQuery, publishedQuery]
					.flatMap(items)
					.map((publication) => publication.creation_source)
					.filter((id) => id && id !== 'unknown')
			)
		].map((id) => ({ id, label: sourceLabel(id) }))
	);
	function clearFilters() {
		search = '';
		setFilterParams({
			channel,
			channels: '',
			tags: '',
			q: '',
			source: '',
			when: '',
			platform: ''
		});
	}
	const sortOptions: { id: PostSort; label: () => string }[] = [
		{ id: 'newest', label: m.postmovo_posts_sort_newest },
		{ id: 'oldest', label: m.postmovo_posts_sort_oldest }
	];
	function selectChannels(ids: string[]) {
		setFilterParams(
			channelSelectionParams(
				ids,
				accounts.map((account) => account.id)
			)
		);
	}

	function formatTime(at: string) {
		return new Date(at).toLocaleTimeString(timeLocale(), {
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
		return new Date(at).toLocaleString(timeLocale(), {
			month: 'short',
			day: 'numeric',
			hour: 'numeric',
			minute: '2-digit',
			timeZone
		});
	}
	// A card's date, with the zone it is shown in.
	function formatWhen(at: string) {
		if (!at) return '';
		return new Date(at).toLocaleString(timeLocale(), {
			month: 'short',
			day: 'numeric',
			hour: 'numeric',
			minute: '2-digit',
			timeZone
		});
	}
	function formatSlot(at: string) {
		const date = new Date(at);
		return `${date.toLocaleDateString(timeLocale(), { weekday: 'short', timeZone })} ${formatTime(at)}`;
	}
	// What made a post, when it was not written here: the AI app, or the API.
	function madeWith(publication: Publication) {
		const app = createdWith(publication);
		if (app) return m.postmovo_publish_created_with({ app });
		const made = publication.creation_source;
		return made && made !== 'web' && made !== 'unknown' ? sourceLabel(made) : '';
	}
	const canConnect = $derived(Boolean(workspaceCtx.currentWorkspace?.can_connect));
	// Refresh connection opens the connect dialog straight on the channel's
	// network sign-in.
	function reconnect(accountId: string) {
		connectDialog.show(accountByID.get(accountId)?.platform);
	}

	function newPost() {
		if (ui.startNewPost()) void goto(resolveAppPath('/'));
	}

	function startSlotPost(event: MouseEvent) {
		if (!ui.startNewPost()) event.preventDefault();
	}

	let busy = $state('');

	// The details drawer. It follows the post in the loaded lists, so it shows
	// a change made from it; a post opened from the calendar that the lists
	// have not loaded keeps the copy it was opened with.
	let drawerOpen = $state(false);
	let drawerPost = $state.raw<Publication | null>(null);
	const drawerRow = $derived.by(() => {
		if (!drawerPost) return null;
		const id = drawerPost.id;
		const fresh = buckets.flatMap(items).find((publication) => publication.id === id);
		return toRow(fresh ?? drawerPost);
	});
	function openPost(publication: Publication) {
		drawerPost = publication;
		drawerOpen = true;
	}
	// The details step through the listed posts without closing.
	const drawerIndex = $derived(
		view === 'list' ? rows.findIndex((row) => row.publication.id === drawerPost?.id) : -1
	);
	function drawerStep(offset: number) {
		const row = drawerIndex < 0 ? undefined : rows[drawerIndex + offset];
		return row && (() => openPost(row.publication));
	}

	// The table's ticked posts, for deleting several at once.
	let selectedIds = $state<string[]>([]);
	let bulkDeleteOpen = $state(false);
	$effect(() => {
		void tab;
		void workspaceId;
		selectedIds = [];
	});
	const selectedPosts = $derived(
		tabPosts.filter(
			(publication) =>
				selectedIds.includes(publication.id) && publicationDeleteKind(publication, canEdit)
		)
	);
	async function deleteSelected(): Promise<DestructiveActionOutcome> {
		let failures = 0;
		let deleted = 0;
		for (const target of selectedPosts) {
			try {
				await createComposerPublicationClient(target.workspace_id).delete(
					target.id,
					target.revision
				);
				deleted += 1;
			} catch {
				failures += 1;
			}
		}
		refreshPublishViews(workspaceId);
		selectedIds = [];
		if (failures > 0)
			return {
				ok: false,
				message:
					failures === 1
						? m.postmovo_posts_delete_failed_one()
						: m.postmovo_posts_delete_some_failed({ count: failures })
			};
		return {
			ok: true,
			successMessage:
				deleted === 1
					? m.postmovo_posts_deleted_one()
					: m.postmovo_posts_deleted({ count: deleted })
		};
	}

	async function shareNow(publication: Publication) {
		busy = `share:${publication.id}`;
		try {
			await createComposerPublicationClient(publication.workspace_id).publishNow(
				publication.id,
				publication.revision
			);
			refreshPublishViews(publication.workspace_id);
			drawerOpen = false;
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
			drawerOpen = false;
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
			drawerOpen = false;
			showToast(m.publication_delivery_retry_queued(), 'success');
		} catch (cause) {
			showToast(toUserMessage(cause, m.activity_delivery_failed()), 'error');
		} finally {
			busy = '';
		}
	}

	// A refused post cannot pass on retry: edit a copy for the channels that did not get it.
	const editRetryKeys = new Map<string, string>();
	async function editAndRetry(publication: Publication, rendition: Rendition) {
		let key = editRetryKeys.get(rendition.id);
		if (!key) {
			key = crypto.randomUUID();
			editRetryKeys.set(rendition.id, key);
		}
		const outcome = await duplicatePublicationAsDraft(unsentPart(publication, rendition.id), {
			idempotencyKey: key,
			failureMessage: m.publication_edit_retry_failed()
		});
		if (outcome.status === 'failed') showToast(outcome.message, 'error');
		if (outcome.status === 'created') await openComposerDialog(postHref(outcome.draft));
	}

	async function dismissFailure(publication: Publication) {
		const response = await client.POST('/publications/{id}/failure-dismissal', {
			params: { path: { id: publication.id } }
		});
		if (response.error) {
			showToast(toUserMessage(response.error, m.activity_dismiss_failed_error()), 'error');
			return;
		}
		refreshPublishViews(publication.workspace_id);
		drawerOpen = false;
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
		if (drawerPost?.id === target.id) drawerOpen = false;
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
			title: postName(publication) || m.common_untitled_post(),
			scheduledAt: publication.scheduled_at ?? ''
		};
		drawerOpen = false;
		planDialogOpen = true;
	}

	// A sent destination can also be deleted from its network (#108).
	let networkTarget = $state.raw<{ publication: Publication; rendition: Rendition } | null>(null);
	let networkDialogOpen = $state(false);
	function requestNetworkDelete(publication: Publication, rendition: Rendition) {
		networkTarget = { publication, rendition };
		networkDialogOpen = true;
	}
	// A post's menu also deletes it from each network it is on.
	function menuEntries(publication: Publication) {
		let entries = publicationEntries(publication);
		if (!canEdit) return entries;
		const out = (publication.renditions ?? []).filter(
			(rendition) => rendition.status === 'published'
		);
		for (const rendition of out) {
			const entry = networkDeleteMenuEntry(rendition, () =>
				requestNetworkDelete(publication, rendition)
			);
			if (!entry || entry.kind !== 'item') continue;
			entries = withNetworkDeleteEntry(entries, {
				...entry,
				id: `delete-from-network:${rendition.id}`,
				label: out.length > 1 ? `${channelOf(rendition).name} · ${entry.label}` : entry.label
			});
		}
		return entries;
	}
	function publicationEntries(publication: Publication) {
		return publicationMenuEntries(publication, {
			canEdit,
			// An editable post opens in the composer; any other opens its details.
			onOpen: () =>
				editableInComposer(publication)
					? void openComposerDialog(postHref(publication))
					: openPost(publication),
			onDuplicate: () => void duplicate(publication),
			duplicating: busy === `duplicate:${publication.id}`,
			onCopyLink: () => void copyPublicationLink(publication),
			onDelete: (event) => requestDelete(event, publication),
			extra: [
				...(editableInComposer(publication)
					? [
							{
								kind: 'item' as const,
								id: 'details',
								label: m.activity_view_details(),
								icon: 'eye' as const,
								run: () => openPost(publication)
							}
						]
					: []),
				...(canEdit && publication.status === 'scheduled'
					? [
							{
								kind: 'item' as const,
								id: 'share-now',
								label: m.postmovo_publish_share_now(),
								icon: 'send' as const,
								disabled: busy !== '',
								run: () => void shareNow(publication)
							}
						]
					: []),
				...(canEdit && publication.status === 'draft' && (publication.renditions ?? []).length > 0
					? [
							{
								kind: 'item' as const,
								id: 'add-to-queue',
								label: m.postmovo_publish_add_to_queue(),
								icon: 'time' as const,
								disabled: busy !== '',
								run: () => void queueDraft(publication)
							}
						]
					: []),
				...(canEdit
					? [
							{
								kind: 'item' as const,
								id: 'tags',
								label: m.common_tags(),
								icon: 'tag' as const,
								run: () => {
									taggingId = publication.id;
									tagsOpen = true;
								}
							}
						]
					: []),
				...(editableInComposer(publication)
					? []
					: [
							{
								kind: 'item' as const,
								id: 'activity',
								label: m.postmovo_post_record_activity(),
								icon: 'history' as const,
								run: () => void goto(postHref(publication))
							}
						])
			]
		});
	}
	// The details drawer shows these as buttons, or is what they open.
	function drawerShows(publication: Publication, entryId: string) {
		if (entryId === 'duplicate')
			return publication.status !== 'scheduled' && publication.status !== 'draft';
		return ['open', 'details', 'share-now', 'add-to-queue'].includes(entryId);
	}
	const pageTitle = $derived(
		channelAccount ? channelName(channelAccount) : m.postmovo_nav_publish()
	);
	function menuLabel(publication: Publication) {
		const title = postName(publication) || m.common_untitled_post();
		return m.publication_menu_actions_for({
			title: shortName(title)
		});
	}
</script>

{#snippet postMenu(publication: Publication, entries = menuEntries(publication))}
	<ObjectActionsMenu
		label={menuLabel(publication)}
		{entries}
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

{#snippet loadMore(query: BucketQuery)}
	{#if query.hasNextPage}
		<div class="flex justify-center pt-2">
			<Button
				variant="outline"
				size="sm"
				disabled={query.isFetchingNextPage}
				onclick={() => {
					if (query === publishedQuery) sentWanted = sent.length + sentStep;
					void query.fetchNextPage();
				}}>{m.common_load_more()}</Button
			>
		</div>
	{/if}
{/snippet}

{#snippet moreUndated()}
	{@render loadMore(draftQuery)}
{/snippet}

<!-- One open time, for every channel that is free then. -->
{#snippet freeTime(time: FreeTime)}
	{@const free = time.accountIds.flatMap((id) => accountByID.get(id) ?? [])}
	{@const names = free.map(channelName).join(', ')}
	<a
		href={resolveAppPath(
			newPostHref({ at: time.at, accountId: time.accountIds.join(',') }, workspaceZone)
		)}
		onclick={startSlotPost}
		class="inline-flex min-h-9 items-center gap-2 rounded-lg border border-dashed px-2.5 text-sm text-muted-foreground transition-colors hover:border-primary/50 hover:bg-primary/5 hover:text-primary focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none [@media(pointer:coarse)]:min-h-11"
		aria-label={m.postmovo_publish_new_at({ time: formatSlot(time.at), channel: names })}
		title={names}
		data-testid="publish-free-slot"
	>
		<ThemeIcon role="add" class="size-3.5" />
		<span class="font-medium text-foreground tabular-nums">{formatSlot(time.at)}</span>
		{#if !channel}
			<span class="flex items-center gap-0.5">
				{#each free.slice(0, 2) as account (account?.id)}
					{#if account}
						<PlatformTile platform={account.platform} glyph={10} class="size-4 rounded-[4px]" />
					{/if}
				{/each}
			</span>
			{#if free.length > 2}<span class="text-xs tabular-nums">+{free.length - 2}</span>{/if}
		{/if}
	</a>
{/snippet}

{#snippet destinationActions(publication: Publication, rendition: Rendition)}
	{@const recovery = deliveryRecoveryAction(rendition.delivery, rendition.status)}
	{@const presence = networkPresence(rendition)}
	{#if rendition.status === 'failed'}
		{#if recovery === 'reconcile'}
			<p class="mt-2 text-xs text-muted-foreground">
				<span class="font-medium text-foreground"
					>{m.postmovo_publish_checking({ platform: getPlatformName(rendition.platform) })}</span
				>
				{m.postmovo_publish_checking_hint({ platform: getPlatformName(rendition.platform) })}
			</p>
		{:else if canEdit && !triesAgain(rendition)}
			{@const signIn = reconnectAction(accountByID.get(rendition.social_account_id))}
			{#if recovery === 'manual_resolution'}
				<p class="mt-2 text-xs text-muted-foreground">
					{m.publication_delivery_manual_resolution_help()}
				</p>
			{/if}
			<div class="mt-2 flex flex-wrap gap-2">
				{#if signIn}
					<Button size="sm" onclick={signIn}>{m.postmovo_publish_reconnect_channel()}</Button>
				{/if}
				{#if recovery === 'manual_resolution' || (recovery === 'retry' && deliveryNeedsEdit(rendition))}
					<Button
						variant={recovery === 'retry' ? 'default' : 'outline'}
						size="sm"
						onclick={() => void editAndRetry(publication, rendition)}
						>{m.publication_delivery_edit_retry()}</Button
					>
				{:else if recovery === 'retry'}
					<!-- After a reconnect the same post can go out again (#50). -->
					<Button
						variant={signIn ? 'outline' : 'default'}
						size="sm"
						disabled={busy !== ''}
						onclick={() => void retry(publication, rendition)}
						>{m.publication_delivery_retry()}</Button
					>
				{/if}
			</div>
		{/if}
	{:else if awaitsVideoApproval(rendition)}
		{#if canEdit}
			<div class="mt-2"><VideoApproval {publication} {rendition} /></div>
		{/if}
	{:else if presence !== 'live'}
		<p class="mt-2 text-xs text-muted-foreground">{@render networkNote(rendition, presence)}</p>
	{/if}
{/snippet}

{#snippet drawerActions(publication: Publication)}
	{@const destinations = (publication.renditions ?? []).length}
	{#if editableInComposer(publication)}
		<Button
			size="sm"
			href={postHref(publication)}
			data-composer-modal
			onclick={() => (drawerOpen = false)}
			><ThemeIcon role="edit" class="size-4" />{m.common_edit()}</Button
		>
	{/if}
	{#if canEdit && publication.status === 'scheduled'}
		<Button
			variant="outline"
			size="sm"
			disabled={busy !== ''}
			onclick={() => void shareNow(publication)}
			><ThemeIcon role="send" class="size-4" />{destinations > 1
				? m.postmovo_publish_share_all_now({ count: destinations })
				: m.postmovo_publish_share_now()}</Button
		>
	{:else if canEdit && publication.status === 'draft'}
		{#if settingsLoaded}
			<Button variant="outline" size="sm" onclick={() => planDraft(publication)}
				>{m.calendar_plan_draft_action()}</Button
			>
		{/if}
		{#if destinations > 0}
			<Button
				variant="outline"
				size="sm"
				disabled={busy !== ''}
				onclick={() => void queueDraft(publication)}>{m.postmovo_publish_add_to_queue()}</Button
			>
		{/if}
	{:else if canEdit}
		<Button
			variant="outline"
			size="sm"
			disabled={busy !== ''}
			onclick={() => void duplicate(publication)}
			><ThemeIcon role="copy" class="size-4" />{m.common_duplicate()}</Button
		>
		{#if publication.status === 'failed' && !publication.failure_dismissed_at}
			<Button variant="ghost" size="sm" onclick={() => void dismissFailure(publication)}
				>{m.common_dismiss()}</Button
			>
		{/if}
	{/if}
	<span class="ms-auto"></span>
	{@render postMenu(
		publication,
		menuEntries(publication).filter((entry) => !drawerShows(publication, entry.id))
	)}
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
	{#if !confined && !frameQuiet}
		<SaveViewButton channelName={channelAccount ? channelName(channelAccount) : ''} />
	{/if}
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

<!-- One post in the calendar's day drawer: the Posts grid's card. -->
{#snippet calendarDayCard(item: CalendarGroup, open: () => void)}
	{@const row = toRow(item.publication, undefined, item.renditions)}
	<PostGridCard
		publication={row.publication}
		channels={row.channels}
		status={row.status}
		tone={row.tone}
		when={formatTime(item.at)}
		note={madeWith(row.publication)}
		warning={row.warning}
		error={row.error}
		tags={tagsFor(postTags.get(row.publication.id), tagList)}
		onopen={open}
	>
		{#snippet menu()}{@render postMenu(row.publication)}{/snippet}
	</PostGridCard>
{/snippet}

{#snippet emptyPosts()}
	{#if sentReading}
		<p class="py-10 text-center text-sm text-muted-foreground" role="status">
			{m.common_loading()}
		</p>
	{:else if filtered}
		<EmptyState
			themeIconRole="search"
			title={m.postmovo_posts_none_match()}
			actionLabel={m.common_clear_filters()}
			onAction={clearFilters}
		/>
	{:else if tab === 'queue' && standing.none}
		<FirstChannel text={m.postmovo_first_channel_publish()} />
	{:else if tab === 'queue'}
		<EmptyState
			themeIconRole="calendar"
			title={m.activity_empty_scheduled_title()}
			description={!canEdit || slotsQuery.isPending
				? undefined
				: freeTimes.length > 0
					? m.postmovo_publish_queue_empty_hint()
					: m.postmovo_publish_queue_empty_slots()}
			actionLabel={canEdit ? m.common_new_post() : undefined}
			onAction={canEdit ? newPost : undefined}
		/>
	{:else if tab === 'approvals'}
		<EmptyState
			themeIconRole="check"
			title={m.postmovo_publish_approvals_empty()}
			description={m.postmovo_publish_approvals_empty_hint()}
		/>
	{:else if tab === 'drafts'}
		<EmptyState
			themeIconRole="file"
			title={m.activity_empty_drafts_title()}
			actionLabel={canEdit ? m.common_new_post() : undefined}
			onAction={canEdit ? newPost : undefined}
		/>
	{:else}
		<EmptyState themeIconRole="file" title={m.activity_empty_published_title()} />
	{/if}
{/snippet}

{#snippet postsView()}
	{#if tab === 'queue' && channel && pausedChannels.has(channel)}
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
	{#if tab === 'queue' && canEdit && freeTimes.length > 0}
		<section
			aria-labelledby="publish-free-times"
			class="mb-4 flex flex-wrap items-center gap-2 max-sm:-mx-4 max-sm:no-scrollbar max-sm:flex-nowrap max-sm:overflow-x-auto max-sm:px-4 max-sm:[&>*]:shrink-0"
			data-testid="publish-free-times"
		>
			<h2 id="publish-free-times" class="me-1 text-sm text-muted-foreground">
				{m.postmovo_posts_free_times()}
			</h2>
			{#each freeTimes as time (time.at)}
				{@render freeTime(time)}
			{/each}
			{#if openTimes.length > freeTimes.length || slotDays < slotWindowMax}
				<Button
					variant="ghost"
					size="sm"
					disabled={slotsQuery.isFetching}
					onclick={moreTimes}
					data-testid="publish-more-times"
					><ThemeIcon role="add" class="size-4" />{m.postmovo_publish_more_times()}</Button
				>
			{/if}
		</section>
	{/if}
	{#if rows.length === 0}
		{@render emptyPosts()}
	{:else if layout === 'grid'}
		<div
			class="grid [grid-template-columns:repeat(auto-fill,minmax(min(100%,17rem),1fr))] gap-3"
			data-testid="posts-grid"
			data-tab={tab}
		>
			{#each rows as row (row.publication.id)}
				<PostGridCard
					publication={row.publication}
					channels={row.channels}
					status={row.status}
					tone={row.tone}
					when={formatWhen(row.at)}
					note={madeWith(row.publication)}
					warning={row.warning}
					error={row.error}
					tags={tagsFor(postTags.get(row.publication.id), tagList)}
					numbers={cardNumbers(row.publication)}
					onopen={() => openPost(row.publication)}
				>
					{#snippet menu()}{@render postMenu(row.publication)}{/snippet}
				</PostGridCard>
			{/each}
		</div>
	{:else}
		{#if selectedIds.length > 0}
			<div
				class="mb-2 flex flex-wrap items-center gap-2 rounded-lg border bg-muted/40 px-3 py-1.5 text-sm"
				data-testid="posts-selection"
			>
				<span class="font-medium">{m.common_selected({ count: selectedIds.length })}</span>
				<span class="ms-auto"></span>
				<Button variant="ghost" size="sm" onclick={() => (selectedIds = [])}
					>{m.video_editor_media_clear_selection()}</Button
				>
				<Button
					variant="outline"
					size="sm"
					disabled={selectedPosts.length === 0}
					onclick={() => (bulkDeleteOpen = true)}
					><ThemeIcon role="delete" class="size-4" />{m.common_delete()}</Button
				>
			</div>
		{/if}
		<PostTable
			{rows}
			{numbersOf}
			{formatWhen}
			selected={canEdit ? selectedIds : undefined}
			onselect={canEdit ? (ids) => (selectedIds = ids) : undefined}
			onopen={openPost}
			menu={postMenu}
		/>
	{/if}
	{@render loadMore(activeQuery)}
	{#if tab === 'sent'}{@render loadMore(failedQuery)}{/if}
{/snippet}

<svelte:head>
	<title>{pageTitle} - PostMovo</title>
</svelte:head>

<PageContainer
	title={pageTitle}
	themeIconRole="calendar"
	headerActionLayout="inline"
	loading={initialLoading}
	loadingLayout="list"
	leading={channelAccount ? channelAvatar : undefined}
	trailing={titleTools}
	meta={channelAccount ? channelGoal : undefined}
>
	{#snippet navigation()}
		{#if tabsShown || !frameQuiet}
			<div class="flex flex-col gap-3">
				{#if tabsShown}
					<PageTabs
						active={tab}
						label={m.postmovo_nav_publish()}
						tabs={shownTabs.map((item) => ({
							id: item.id,
							href: tabPath(item.id),
							label: item.label(),
							testId: `publish-tab-${item.id}`,
							locked:
								item.id === 'approvals' && approvalsForSale ? m.postmovo_plan_x_paid() : undefined,
							total: tabCounts[item.id]
						}))}
					/>
				{/if}
				{#if !frameQuiet}
					<div class="flex flex-wrap items-center gap-2" data-testid="publish-toolbar">
						<PostFilterMenu
							accounts={channelAccount ? [] : accounts}
							channels={pickedChannels}
							{channelName}
							onchannels={selectChannels}
							tags={tagList}
							tagIds={tagFilter}
							ontags={selectTags}
							{source}
							{sources}
							onsource={(value) => setFilterParams({ source: value })}
							range={view === 'list' ? range : ''}
							onrange={(value) => setFilterParams({ when: value })}
							dated={view === 'list'}
							onclear={clearFilters}
						/>
						{#if platforms.length > 1 && !channelAccount}
							<Select.Root
								type="single"
								value={platform || 'all'}
								onValueChange={(value) =>
									setFilterParams({ platform: value === 'all' ? '' : value })}
							>
								<Select.Trigger
									class="w-auto"
									aria-label={m.calendar_platform_filter()}
									data-testid="publish-platform"
								>
									{platform ? getPlatformName(platform) : m.postmovo_posts_all_platforms()}
								</Select.Trigger>
								<Select.Content align="start">
									<Select.Item value="all">{m.postmovo_posts_all_platforms()}</Select.Item>
									{#each platforms as id (id)}
										<Select.Item value={id}>{getPlatformName(id)}</Select.Item>
									{/each}
								</Select.Content>
							</Select.Root>
						{/if}
						<PublishViewSwitch
							view={view === 'calendar' ? 'calendar' : layout}
							{layoutKey}
							calendar={!confined}
						/>
						<!-- The calendar is always in time order. -->
						{#if view === 'list'}
							<Select.Root
								type="single"
								value={sort}
								onValueChange={(value) =>
									setFilterParams({
										sort: value === (tab === 'queue' ? 'oldest' : 'newest') ? '' : value
									})}
							>
								<Select.Trigger
									class="w-auto max-sm:order-1"
									aria-label={m.common_sort_by()}
									data-testid="publish-sort"
								>
									<ThemeIcon role="sort" class="size-4 sm:hidden" />
									<span class="max-sm:sr-only">
										{m.postmovo_posts_sort({
											order: sortOptions.find((option) => option.id === sort)?.label() ?? ''
										})}
									</span>
								</Select.Trigger>
								<Select.Content align="start">
									{#each sortOptions as option (option.id)}
										<Select.Item value={option.id}>{option.label()}</Select.Item>
									{/each}
								</Select.Content>
							</Select.Root>
						{/if}
						<ListSearch
							label={m.common_search_posts()}
							bind:value={search}
							class="flex-1 basis-32 max-sm:order-1 sm:ms-auto sm:w-56 sm:flex-none sm:basis-auto"
						/>
						{#if settingsLoaded}
							<div class="max-sm:order-1">
								<TimeZoneMenu value={timeZone} {workspaceZone} onchange={chooseZone} />
							</div>
						{/if}
					</div>
				{/if}
			</div>
		{/if}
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
							<Button variant="focal" size="sm" onclick={() => reconnect(account.id)}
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
				<Button
					variant="outline"
					size="sm"
					onclick={() => {
						void activeQuery.refetch();
						if (tab === 'sent') void failedQuery.refetch();
					}}>{m.common_refresh()}</Button
				>
			{/snippet}
		</InlineNotice>
	{/if}
	{#if newcomer && (view === 'calendar' || tab === 'queue' || tab === 'sent')}
		<FirstChannel text={m.postmovo_first_channel_publish()} />
	{:else if view === 'calendar'}
		<PublishCalendar
			{workspaceId}
			{timeZone}
			{workspaceZone}
			weekStartsOn={workspaceCtx.weekStartsOn}
			{channel}
			{channels}
			matches={matchesPost}
			tagsOf={(publication) => tagsFor(postTags.get(publication.id), tagList)}
			{canEdit}
			{accountByID}
			{formatTime}
			onNewPost={startSlotPost}
			onOpenPost={(item) => openPost(item.publication)}
			dayCard={calendarDayCard}
			undated={undatedDrafts}
			draftHref={postHref}
			onPlanDraft={planDraft}
			undatedFooter={moreUndated}
		/>
	{:else if tab === 'approvals' && approvalsForSale}
		<PaidFeatureNotice
			title={m.postmovo_paid_approvals_title()}
			body={m.postmovo_paid_approvals_body()}
			trialAvailable={plan.trialAvailable}
			canManage={plan.canManage}
		/>
	{:else}
		{@render postsView()}
	{/if}
</PageContainer>

<PostDrawer
	bind:open={drawerOpen}
	row={drawerRow}
	workspaceId={openWorkspaceId}
	{accountByID}
	{formatDateTime}
	tags={drawerRow ? tagsFor(postTags.get(drawerRow.publication.id), tagList) : []}
	numbers={sentNumbers}
	canRefresh={canEdit}
	previous={drawerStep(-1)}
	next={drawerStep(1)}
	destination={destinationActions}
	footer={drawerActions}
/>

<DestructiveConfirmDialog
	bind:open={bulkDeleteOpen}
	title={selectedPosts.length === 1
		? m.day_posts_delete_confirm()
		: m.postmovo_posts_delete_selected({ count: selectedPosts.length })}
	description={m.postmovo_posts_delete_selected_body()}
	onConfirm={deleteSelected}
/>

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
	channelName={networkTarget ? channelOf(networkTarget.rendition).name : ''}
	when={networkTarget
		? formatDateTime(renditionSentTime(networkTarget.publication, networkTarget.rendition))
		: ''}
	onDeleted={() => networkTarget && refreshPublishViews(networkTarget.publication.workspace_id)}
	onReconnect={canConnect && networkTarget
		? () => networkTarget && reconnect(networkTarget.rendition.social_account_id)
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
