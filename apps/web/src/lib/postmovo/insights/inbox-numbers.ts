// How comments were answered: the numbers of the Inbox page of Analytics.
import { keepPreviousData } from '@tanstack/svelte-query';
import { client } from '#lib/api/client.ts';
import type { components } from '#lib/api/types.js';
import { m } from '#lib/paraglide/messages.js';
import { queryGET } from '#lib/query/transport.ts';
import { inSteps, stepLength, type StepLength } from './breakdown.ts';
import type { RangeFilters } from './insights.ts';

type Schemas = components['schemas'];
export type InboxNumbers = Schemas['InboxNumbers'];
export type InboxDay = Schemas['InboxDay'];
export type InboxResponseTime = Schemas['InboxResponseTime'];

export function inboxAnalyticsQueryOptions(
	workspaceId: string,
	filters: RangeFilters & { accountIds: readonly string[] }
) {
	const { days, from, to } = filters;
	const accounts = filters.accountIds.join(',');
	return {
		staleTime: 60_000,
		placeholderData: keepPreviousData,
		enabled: Boolean(workspaceId),
		queryKey: ['postmovo', 'inbox-analytics', workspaceId, days, from, to, accounts] as const,
		queryFn: async ({ signal }: { signal: AbortSignal }) => {
			const { data } = await queryGET({
				signal,
				fallback: m.analytics_failed_load(),
				request: (requestSignal) =>
					client.GET('/analytics/inbox', {
						params: {
							query: {
								workspace_id: workspaceId,
								days,
								from,
								to,
								account_ids: accounts || undefined
							}
						},
						signal: requestSignal
					})
			});
			return data;
		}
	};
}

/** What the chart can draw. */
export const inboxKeys = ['received', 'replied', 'waiting', 'rate'] as const;
export type InboxKey = (typeof inboxKeys)[number];
type Counts = Pick<InboxNumbers, 'received' | 'replied' | 'answered'>;

/** One number; the rate, in percent, is nothing while no comments came in. */
export function inboxNumber(counts: Counts, key: InboxKey): number | null {
	if (key === 'waiting') return counts.received - counts.answered;
	if (key === 'rate') return counts.received ? (counts.answered / counts.received) * 100 : null;
	return counts[key];
}

type Range = { start: string; end: string };
/** A line reads well day by day for as long as a month. */
export function inboxStep(range: Range): StepLength {
	const days = (Date.parse(range.end) - Date.parse(range.start)) / 86_400_000 + 1;
	return days <= 31 ? 'day' : stepLength(range);
}

export function inboxOverTime(
	days: readonly Pick<InboxDay, 'date' | keyof Counts>[],
	range: Range,
	length: StepLength
) {
	return inSteps(days, range, length).map(({ start, days: within }) => {
		const total: Counts = { received: 0, replied: 0, answered: 0 };
		for (const day of within) {
			total.received += day.received;
			total.replied += day.replied;
			total.answered += day.answered;
		}
		return { start, total };
	});
}

/** The steps as spans, such as from 1 to 4 hours; the last has no end. */
export function responseSpans(times: readonly InboxResponseTime[]) {
	return times.map(({ hours, replies }, index) => ({
		from: times[index - 1]?.hours ?? 0,
		to: hours || undefined,
		replies
	}));
}
