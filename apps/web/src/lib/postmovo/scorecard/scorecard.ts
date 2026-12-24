// PostMovo fork: Buffer's scorecard. The week streak, this week's posting goal
// and the comment score, read from one server summary that Home and the sidebar
// streak share.
import { getLocaleTag } from '#lib/i18n.ts';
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

// A wait as its two largest units, in the person's language: 45m, 3h 10m, 1d 4h.
export function formatWait(minutes: number): string {
	const total = Math.max(0, Math.round(minutes));
	const units = [
		['day', Math.floor(total / 1440)],
		['hour', Math.floor((total % 1440) / 60)],
		['minute', total % 60]
	] as const;
	const first = units.findIndex(([, count]) => count > 0);
	const shown = first < 0 ? units.slice(2) : units.slice(first, first + 2);
	return shown
		.filter(([, count], index) => count > 0 || index === 0)
		.map(([unit, count]) =>
			new Intl.NumberFormat(getLocaleTag(), {
				style: 'unit',
				unit,
				unitDisplay: 'narrow'
			}).format(count)
		)
		.join(' ');
}
