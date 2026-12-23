// PostMovo fork: the plain rules behind Home's greeting and Up next.

export type Greeting = 'morning' | 'afternoon' | 'evening';

// The greeting for an hour of the day (0-23) in the workspace's time zone.
export function greetingFor(hour: number): Greeting {
	if (hour >= 5 && hour < 12) return 'morning';
	if (hour >= 12 && hour < 18) return 'afternoon';
	return 'evening';
}

// What to call somebody who has not set a display name: the usernames given
// at sign-up end in random characters.
export function nameFromEmail(email: string): string {
	return email.split('@')[0].split('+')[0];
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

// Up next on Home: each day's posts and its first open time, in the order of
// the day. One open time is enough: a full schedule never buries the posts.
export function upNextEntries<T extends { kind: string }>(
	entries: readonly T[],
	postsPerDay: number
): T[] {
	const slot = entries.find((entry) => entry.kind === 'slot');
	const posts = entries.filter((entry) => entry.kind === 'post').slice(0, postsPerDay);
	return entries.filter((entry) => entry === slot || posts.includes(entry));
}

export const startStepIDs = ['channels', 'post', 'agent'] as const;
export type StartStepID = (typeof startStepIDs)[number];
export type StartStep = { id: StartStepID; done: boolean; next: boolean };

// Get started on Home: three steps in a fixed order. The first one still open
// is the next thing to do. While the facts are loading nothing is marked next,
// so no button flashes as the main action.
export function startSteps(facts: {
	ready: boolean;
	channels: number;
	posts: number;
	agents: number;
}): StartStep[] {
	const done = {
		channels: facts.channels > 0,
		post: facts.posts > 0,
		agent: facts.agents > 0
	} satisfies Record<StartStepID, boolean>;
	const next = facts.ready ? startStepIDs.find((id) => !done[id]) : undefined;
	return startStepIDs.map((id) => ({ id, done: done[id], next: id === next }));
}

export function startProgress(steps: readonly Pick<StartStep, 'done'>[]) {
	const done = steps.filter((step) => step.done).length;
	return {
		done,
		total: steps.length,
		percent: steps.length ? Math.round((done / steps.length) * 100) : 0,
		complete: steps.length > 0 && done === steps.length
	};
}
