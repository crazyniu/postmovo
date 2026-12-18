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

// Entries due before a moment: posts and open times in the coming week.
export function countBefore<T extends { kind: string; at: string }>(
	entries: readonly T[],
	kind: T['kind'],
	until: number
): number {
	return entries.filter((entry) => entry.kind === kind && Date.parse(entry.at) < until).length;
}

// A compact count, such as 8.4k, or a dash when the platform measured nothing.
export function compactCount(
	value: number | undefined,
	measured: number | undefined,
	locale: string
) {
	if (value === undefined || !measured) return '–';
	return new Intl.NumberFormat(locale, { notation: 'compact', maximumFractionDigits: 1 }).format(
		value
	);
}
