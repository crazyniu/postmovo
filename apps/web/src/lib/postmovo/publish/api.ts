// PostMovo fork: reads and actions of the Publish page that upstream has no
// client for: each channel's free posting slots, and Add to Queue.
import { schedulingQueryKeys } from '@openpost/query-catalog';
import { client } from '#lib/api/client.ts';
import { apiProblem } from '#lib/errors.ts';
import { m } from '#lib/paraglide/messages.js';
import { queryClient } from '#lib/query/client.ts';
import { queryGET } from '#lib/query/transport.ts';
import { ui } from '#lib/stores/ui.svelte.ts';
import { scorecardQueryKey } from '#lib/postmovo/scorecard/scorecard.ts';
import type { Publication } from './queue.ts';

/** The time the server looks ahead for a free slot, at most. */
const freeSlotRange = 42 * 24 * 3_600_000;

/** The next free posting time of every channel, or of the named ones. */
export function nextFreeSlotsQueryOptions(
	workspaceId: string,
	search: {
		accountIds?: readonly string[];
		/** A post that looks for a new time: its own count as free. */
		publicationId?: string;
		/** A random delay can move a post ahead of its time, so the time lies further ahead. */
		delayMinutes?: number;
	} = {}
) {
	const { accountIds = [], publicationId, delayMinutes = 0 } = search;
	return {
		staleTime: 30_000,
		refetchOnWindowFocus: true,
		enabled: Boolean(workspaceId),
		queryKey: [
			'postmovo',
			'channel-free-slots',
			workspaceId,
			{ accountIds: [...accountIds].sort(), publicationId, delayMinutes }
		] as const,
		queryFn: async ({ signal }: { signal: AbortSignal }) => {
			const from = Date.now() + delayMinutes * 60_000;
			const { data } = await queryGET({
				signal,
				fallback: m.compose_next_free_slot_failed(),
				request: (requestSignal) =>
					client.GET('/posting-schedules/channel-free-slots', {
						params: {
							query: {
								workspace_id: workspaceId,
								from: new Date(from).toISOString(),
								to: new Date(from + freeSlotRange).toISOString(),
								per_channel: 1,
								account_ids: accountIds.join(',') || undefined,
								publication_id: publicationId || undefined
							}
						},
						signal: requestSignal
					})
			});
			return data.items ?? [];
		}
	};
}

export const wholeQueuePages = 10;
// Reads on through a list of scheduled posts, a page after the other. Call it
// from an effect; a page that fails to load ends it.
export function loadWholeQueue(query: {
	hasNextPage: boolean;
	isFetching: boolean;
	isFetchNextPageError: boolean;
	data?: { pages: unknown[] };
	fetchNextPage: () => void;
}) {
	if (!query.hasNextPage || query.isFetching || query.isFetchNextPageError) return;
	if ((query.data?.pages.length ?? 0) < wholeQueuePages) query.fetchNextPage();
}

// After a post changes: refresh upstream's lists, the calendar, and the PostMovo
// counts and slots.
export function refreshPublishViews(workspaceId: string) {
	ui.invalidatePublications(
		{ workspaceId, scopes: ['activity', 'calendar', 'drafts'] },
		{ immediate: true }
	);
	void queryClient.invalidateQueries({
		queryKey: schedulingQueryKeys.publicationLists(workspaceId)
	});
	void queryClient.invalidateQueries({
		queryKey: ['postmovo', 'channel-queue-counts', workspaceId]
	});
	void queryClient.invalidateQueries({ queryKey: ['postmovo', 'channel-free-slots', workspaceId] });
	void queryClient.invalidateQueries({ queryKey: ['postmovo', 'posting-goals', workspaceId] });
	void queryClient.invalidateQueries({ queryKey: scorecardQueryKey(workspaceId) });
}

// Buffer's weekly posting goal: each channel's goal and the posts it sent in
// the week from `from` to `before`.
export function postingGoalsQueryOptions(workspaceId: string, from: string, before: string) {
	return {
		staleTime: 30_000,
		refetchOnWindowFocus: true,
		enabled: Boolean(workspaceId),
		queryKey: ['postmovo', 'posting-goals', workspaceId, from, before] as const,
		queryFn: async ({ signal }: { signal: AbortSignal }) => {
			const { data } = await queryGET({
				signal,
				fallback: m.postmovo_goal_load_failed(),
				request: (requestSignal) =>
					client.GET('/posting-schedules/posting-goals', {
						params: { query: { workspace_id: workspaceId, from, before } },
						signal: requestSignal
					})
			});
			return data.items;
		}
	};
}

// Sets how many posts a channel should send each week; 0 removes the goal.
export async function setPostingGoal(
	workspaceId: string,
	accountId: string,
	weeklyPosts: number
): Promise<void> {
	const result = await client.PUT('/accounts/{id}/posting-goal', {
		params: { path: { id: accountId } },
		body: { weekly_posts: weeklyPosts }
	});
	if (result.error) throw apiProblem(result);
	await queryClient.invalidateQueries({ queryKey: ['postmovo', 'posting-goals', workspaceId] });
	void queryClient.invalidateQueries({ queryKey: scorecardQueryKey(workspaceId) });
}

// Add to Queue: every channel of the draft takes its own next free slot.
export async function addToQueue(publication: Publication): Promise<void> {
	const result = await client.POST('/publications/{id}/queue', {
		params: { path: { id: publication.id } },
		body: { expected_revision: publication.revision }
	});
	if (result.error) throw apiProblem(result);
	refreshPublishViews(publication.workspace_id);
}

// A YouTube video that an app planned goes out once a person approved it.
export async function approveVideo(
	publication: Pick<Publication, 'id' | 'revision' | 'workspace_id'>,
	accountId: string
): Promise<void> {
	const result = await client.POST('/publications/{id}/channels/{account_id}/approve', {
		params: { path: { id: publication.id, account_id: accountId } },
		body: { expected_revision: publication.revision }
	});
	if (result.error) throw apiProblem(result);
	refreshPublishViews(publication.workspace_id);
}

// Calendar: a dated draft loses its day and goes back under "No date".
export async function unplanDraft(
	publication: Pick<Publication, 'id' | 'revision' | 'workspace_id'>
): Promise<void> {
	const result = await client.PUT('/publications/{id}', {
		params: { path: { id: publication.id } },
		body: { expected_revision: publication.revision, clear_schedule: true }
	});
	if (result.error) throw apiProblem(result);
	refreshPublishViews(publication.workspace_id);
}

// Calendar drag: some or all networks of a post take a new time; the others
// keep theirs. Returns the post as saved, so Undo can move it back on its new
// revision.
export async function rescheduleVariants(
	publication: Publication,
	[variantId, ...others]: readonly string[],
	scheduledAt: string
): Promise<Publication> {
	const result = await client.POST('/publications/{id}/variants/{variant_id}/reschedule', {
		params: { path: { id: publication.id, variant_id: variantId } },
		body: {
			expected_revision: publication.revision,
			scheduled_at: scheduledAt,
			other_variant_ids: others
		}
	});
	if (result.error) throw apiProblem(result);
	refreshPublishViews(publication.workspace_id);
	return result.data;
}
