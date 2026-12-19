// PostMovo fork: Buffer's scorecard. The week streak, this week's posting goal
// and the comment score, read from one server summary that Home, the sidebar
// streak and Community share.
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

// The streak shows once something was ever sent in the weeks the server reads.
export function hasStreakHistory(streak: Scorecard['streak'] | undefined) {
	if (!streak) return false;
	return streak.weeks > 0 || (streak.history ?? []).some((week) => week.sent > 0);
}

// What keeps the streak going, for the sidebar popover.
export type StreakState = 'on-track' | 'at-risk' | 'start';
export function streakState(streak: Scorecard['streak']): StreakState {
	if (streak.on_track) return 'on-track';
	return streak.weeks > 0 ? 'at-risk' : 'start';
}
