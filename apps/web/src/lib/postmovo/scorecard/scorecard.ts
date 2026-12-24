// PostMovo fork: Buffer's scorecard. The week streak, this week's posting goal
// and the comment score, read from one server summary that Home and the sidebar
// streak share.
import { client } from '#lib/api/client.ts';
import type { components } from '#lib/api/types.js';
import { m } from '#lib/paraglide/messages.js';
import { queryGET } from '#lib/query/transport.ts';

export type Scorecard = components['schemas']['GetScorecardOutputBody'];

export function scorecardQueryKey(workspaceId: string) {
	return ['postmovo', 'scorecard', workspaceId] as const;
}

export function scorecardQueryOptions(workspaceId: string, timeZone: string, weekStartsOn: number) {
	return {
		staleTime: 60_000,
		refetchOnWindowFocus: true,
		enabled: Boolean(workspaceId),
		queryKey: [...scorecardQueryKey(workspaceId), timeZone, weekStartsOn] as const,
		queryFn: async ({ signal }: { signal: AbortSignal }) => {
			const { data } = await queryGET({
				signal,
				fallback: m.postmovo_scorecard_load_failed(),
				request: (requestSignal) =>
					client.GET('/scorecard', {
						params: {
							query: {
								workspace_id: workspaceId,
								time_zone: timeZone,
								week_starts_on: weekStartsOn
							}
						},
						signal: requestSignal
					})
			});
			return data;
		}
	};
}

// A wait as its two largest units: 45m, 3h 10m, 1d 4h.
export function formatWait(minutes: number): string {
	const total = Math.max(0, Math.round(minutes));
	const days = Math.floor(total / 1440);
	const hours = Math.floor((total % 1440) / 60);
	const mins = total % 60;
	if (days > 0) return hours > 0 ? `${days}d ${hours}h` : `${days}d`;
	if (hours > 0) return mins > 0 ? `${hours}h ${mins}m` : `${hours}h`;
	return `${mins}m`;
}
