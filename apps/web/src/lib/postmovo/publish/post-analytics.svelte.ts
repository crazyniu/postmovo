// PostMovo fork: the numbers of one post for its details: what each channel
// reports, how often the post was seen day by day, and asking the networks for
// newer ones. Reading asks no network for anything.
import { createQuery } from '@tanstack/svelte-query';
import { analyticsQueryKeys, publicationAnalyticsQueryOptions } from '@openpost/query-catalog';
import { client } from '#lib/api/client.ts';
import { toUserMessage } from '#lib/errors.ts';
import { m } from '#lib/paraglide/messages.js';
import { analyticsQueryAPI } from '#lib/query/analytics.ts';
import { queryClient } from '#lib/query/client.ts';
import { showToast } from '#lib/toast.ts';
import { givesNoNumbers, type ChannelReport } from './missing-numbers.ts';
import { numbersByRendition, sumNumbers, type PostNumbers } from './post-numbers.ts';

interface Source {
	workspaceId: string;
	publicationId: string;
	/** The post's channels that went out. */
	renditionIds: readonly string[];
	/** When it went out. */
	sentAt: string;
	/** Numbers the page already has, shown until the post's own are read. */
	held?: ReadonlyMap<string, PostNumbers>;
	enabled: boolean;
}

// The networks answer within seconds. One that takes longer is left to itself:
// its numbers are there the next time the post is opened.
const pollIntervalMs = 2_000;
const pollTimeoutMs = 60_000;
const twoDaysMs = 2 * 86_400_000;

export type PostAnalytics = ReturnType<typeof createPostAnalytics>;

export function createPostAnalytics(source: () => Source) {
	const post = $derived(source());
	const query = createQuery(() => ({
		...publicationAnalyticsQueryOptions(analyticsQueryAPI, post.workspaceId, post.publicationId),
		enabled: post.enabled && Boolean(post.workspaceId) && post.renditionIds.length > 0
	}));
	const reports = $derived(query.data?.renditions ?? undefined);
	const reportByRendition = $derived(
		new Map<string, ChannelReport>(
			(reports ?? []).map((report) => [report.rendition_id ?? '', report])
		)
	);
	const byRendition = $derived(
		reports
			? numbersByRendition([{ content: reports }])
			: (post.held ?? new Map<string, PostNumbers>())
	);
	const totals = $derived(sumNumbers(post.renditionIds, byRendition));
	const updatedAt = $derived(
		(reports ?? [])
			.map((report) => report.collected_at ?? '')
			.sort()
			.at(-1) ?? ''
	);

	// The post being refreshed; stepping to another one leaves it behind.
	let asked = $state('');

	async function refresh() {
		const { workspaceId, publicationId } = post;
		if (asked === publicationId) return;
		asked = publicationId;
		try {
			const { data, error } = await client.POST('/analytics/refresh', {
				body: { workspace_id: workspaceId, publication_id: publicationId }
			});
			if (error || !data) throw error ?? new Error(m.analytics_refresh_failed());
			if (data.queued === 0) {
				showToast(m.postmovo_numbers_newest(), 'info');
				return;
			}
			const deadline = Date.now() + pollTimeoutMs;
			let reading = true;
			while (reading && asked === publicationId && Date.now() < deadline) {
				await new Promise((done) => setTimeout(done, pollIntervalMs));
				const answer = await queryClient.fetchQuery({
					...publicationAnalyticsQueryOptions(analyticsQueryAPI, workspaceId, publicationId),
					staleTime: 0
				});
				reading = answer.refreshing;
			}
			// The lists show the same numbers.
			await queryClient.invalidateQueries({ queryKey: analyticsQueryKeys.all(workspaceId) });
		} catch (error) {
			showToast(toUserMessage(error, m.analytics_refresh_failed()), 'error');
		} finally {
			if (asked === publicationId) asked = '';
		}
	}

	return {
		get byRendition(): ReadonlyMap<string, PostNumbers> {
			return byRendition;
		},
		get reportByRendition(): ReadonlyMap<string, ChannelReport> {
			return reportByRendition;
		},
		get totals() {
			return totals;
		},
		/** None of its networks ever gives numbers for a post. */
		get none() {
			return (
				reports !== undefined &&
				post.renditionIds.every((id) => givesNoNumbers(reportByRendition.get(id)))
			);
		},
		/** Views or impressions so far, at the end of each day they were read. */
		get growth() {
			return query.data?.growth ?? [];
		},
		/** The curve of a post older than two days, still being read: its place is kept. */
		get growthLoading() {
			return query.isPending && !query.isError && Date.now() - Date.parse(post.sentAt) > twoDaysMs;
		},
		get updatedAt() {
			return updatedAt;
		},
		get loading() {
			return query.isPending && !query.isError;
		},
		get failed() {
			return query.isError && !query.data;
		},
		retry: () => void query.refetch(),
		get refreshing() {
			return asked !== '' && asked === post.publicationId;
		},
		refresh
	};
}
