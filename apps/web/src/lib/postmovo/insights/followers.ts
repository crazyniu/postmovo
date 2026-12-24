// The accounts' followers as lines of one chart.
import type { components } from '#lib/api/types.js';
import { seriesColors, slotAt } from './series-colors.ts';

type Account = components['schemas']['AccountOverview'];
export type FollowerDay = { date: string; values: ReadonlyMap<string, number> };
export type FollowerLine = { account: Account; color: string };
type FollowerChart = { lines: FollowerLine[]; days: FollowerDay[]; total: number };

const atMost = 5;
const latest = (account: Account) => account.follower_series?.at(-1)?.value ?? 0;

/**
 * The accounts with the most followers among the shown ones. A colour belongs
 * to an account, so filtering does not repaint the ones that stay.
 */
export function followerLines(
	accounts: readonly Account[],
	shown: readonly string[]
): FollowerChart {
	const ranked = accounts
		.filter((account) => (account.follower_series ?? []).length > 0)
		.toSorted((a, b) => latest(b) - latest(a) || a.id.localeCompare(b.id));
	const visible = ranked.filter((account) => !shown.length || shown.includes(account.id));
	const drawn = visible.slice(0, atMost);
	const colors = seriesColors(
		drawn.map((account) => account.id),
		(id) => slotAt(ranked.findIndex((account) => account.id === id))
	);
	const lines = drawn.map((account) => ({ account, color: colors.get(account.id) ?? '' }));

	// Accounts are read on different days; each keeps its last count until the next.
	const dates = [
		...new Set(
			drawn.flatMap((account) => (account.follower_series ?? []).map((point) => point.date))
		)
	].sort();
	const counts = new Map<string, number>();
	const days = dates.map((date) => {
		for (const account of drawn) {
			const point = account.follower_series?.find((candidate) => candidate.date === date);
			if (point) counts.set(account.id, point.value);
		}
		return { date, values: new Map(counts) };
	});
	return { lines, days, total: visible.reduce((sum, account) => sum + latest(account), 0) };
}
