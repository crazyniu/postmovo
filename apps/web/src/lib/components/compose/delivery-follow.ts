import { deliveryOutcomeBucket } from '#lib/delivery-outcome.ts';
import type { DeliveryOutcome } from './composer-host';

const FIRST_WAIT_MS = 2_000;
const LONGEST_WAIT_MS = 15_000;
// A network can take most of an hour to check a video: after ten minutes one look
// a minute is enough.
const OFTEN_FOR_MS = 10 * 60_000;
const LATER_WAIT_MS = 60_000;
const STOP_AFTER_MS = 60 * 60_000;

function pause(ms: number, signal: AbortSignal): Promise<void> {
	return new Promise((resolve) => {
		const done = () => {
			clearTimeout(timer);
			signal.removeEventListener('abort', done);
			resolve();
		};
		const timer = setTimeout(done, ms);
		signal.addEventListener('abort', done, { once: true });
	});
}

/**
 * The channels once one of them goes out again: that one waits for its new
 * outcome, whatever its last try said, and the others keep theirs.
 */
export function withRetried(outcomes: DeliveryOutcome[], retriedID: string): DeliveryOutcome[] {
	return outcomes.map((outcome) => {
		if (outcome.id !== retriedID) return outcome;
		const { id, platform, social_account_id, target_key } = outcome;
		return { id, platform, social_account_id, target_key, status: 'scheduled' };
	});
}

/**
 * Reads the stored result of a publish until every destination has finished.
 * Publishing runs in the background, so the first answer always says "pending".
 */
export async function followDelivery(input: {
	outcomes: DeliveryOutcome[];
	read: (signal: AbortSignal) => Promise<DeliveryOutcome[]>;
	onChange: (outcomes: DeliveryOutcome[]) => void;
	signal: AbortSignal;
}): Promise<void> {
	let outcomes = input.outcomes;
	let wait = FIRST_WAIT_MS;
	let waited = 0;
	while (
		waited < STOP_AFTER_MS &&
		outcomes.some((outcome) => deliveryOutcomeBucket(outcome) === 'pending')
	) {
		await pause(wait, input.signal);
		if (input.signal.aborted) return;
		waited += wait;
		wait = waited < OFTEN_FOR_MS ? Math.min(wait * 1.5, LONGEST_WAIT_MS) : LATER_WAIT_MS;
		let stored: DeliveryOutcome[];
		try {
			stored = await input.read(input.signal);
		} catch {
			// A missed read is not a failed post: keep what is shown and read again.
			continue;
		}
		if (input.signal.aborted) return;
		const byID = new Map(stored.map((outcome) => [outcome.id, outcome]));
		outcomes = outcomes.map((outcome) => byID.get(outcome.id) ?? outcome);
		input.onChange(outcomes);
	}
}
