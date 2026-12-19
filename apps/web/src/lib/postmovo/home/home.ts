// PostMovo fork: the plain rules behind Buffer's Home page.

export type Greeting = 'morning' | 'afternoon' | 'evening';

// The greeting for an hour of the day (0-23) in the workspace's time zone.
export function greetingFor(hour: number): Greeting {
	if (hour >= 5 && hour < 12) return 'morning';
	if (hour >= 12 && hour < 18) return 'afternoon';
	return 'evening';
}

// The hour of the day at a moment in a time zone.
export function hourInZone(at: Date, timeZone: string): number {
	const hour = new Intl.DateTimeFormat('en-US', {
		timeZone,
		hour: 'numeric',
		hourCycle: 'h23'
	}).format(at);
	return Number(hour) % 24;
}

export type SetupStep = 'channel' | 'post' | 'claude' | 'times';
export const setupSteps: readonly SetupStep[] = ['channel', 'post', 'claude', 'times'];

// The first step not yet done, opened beside the checklist; null when all are done.
export function nextSetupStep(done: ReadonlySet<SetupStep>): SetupStep | null {
	return setupSteps.find((step) => !done.has(step)) ?? null;
}

// Up next on Home: each day's posts, then only its first open time, so a
// full schedule never buries the posts.
export function upNextEntries<T extends { kind: string }>(
	entries: readonly T[],
	postsPerDay: number
): T[] {
	const posts = entries.filter((entry) => entry.kind === 'post').slice(0, postsPerDay);
	const slot = entries.find((entry) => entry.kind === 'slot');
	return slot ? [...posts, slot] : posts;
}

// The weekday a week ends on, for "send a post by Sunday": the day before the
// next week starts. weekStart is a YYYY-MM-DD date.
export function weekEndDay(weekStart: string, locale: string): string {
	const date = new Date(`${weekStart}T12:00:00Z`);
	date.setUTCDate(date.getUTCDate() + 6);
	return date.toLocaleDateString(locale, { weekday: 'long', timeZone: 'UTC' });
}
