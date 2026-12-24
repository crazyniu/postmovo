import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { DeliveryOutcome } from './composer-host';
import { followDelivery, withRetried } from './delivery-follow';

const outcome = (id: string, status: string): DeliveryOutcome => ({
	id,
	status,
	platform: 'threads',
	social_account_id: `account-${id}`,
	target_key: ''
});

describe('followDelivery', () => {
	beforeEach(() => vi.useFakeTimers());
	afterEach(() => vi.useRealTimers());

	it('shows each stored result and stops once every destination has finished', async () => {
		const answers = [
			[outcome('a', 'published'), outcome('b', 'queued')],
			[outcome('a', 'published'), outcome('b', 'failed')]
		];
		const read = vi.fn(async () => answers[read.mock.calls.length - 1]);
		const seen: string[][] = [];
		const done = followDelivery({
			outcomes: [outcome('a', 'scheduled'), outcome('b', 'scheduled')],
			read,
			onChange: (outcomes) => seen.push(outcomes.map((item) => item.status)),
			signal: new AbortController().signal
		});
		await vi.runAllTimersAsync();
		await done;
		expect(seen).toEqual([
			['published', 'queued'],
			['published', 'failed']
		]);
		expect(read).toHaveBeenCalledTimes(2);
	});

	it('shows a channel that goes out again on its way, then its new outcome', async () => {
		const refused: DeliveryOutcome = {
			...outcome('b', 'failed'),
			delivery: {
				target_key: '',
				state: 'rejected',
				recovery_action: 'retry',
				current_attempt_id: 'attempt-1',
				current_attempt_number: 1,
				current_attempt_created_at: '2026-12-24T08:00:00Z'
			}
		};
		const again = withRetried([outcome('a', 'published'), refused], 'b');
		expect(again).toEqual([outcome('a', 'published'), outcome('b', 'scheduled')]);

		// The older refusal stays stored until the worker sends the post.
		const answers = [{ ...refused, status: 'scheduled' }, outcome('b', 'published')];
		const read = vi.fn(async () => [answers[read.mock.calls.length - 1]]);
		const seen: string[][] = [];
		const done = followDelivery({
			outcomes: again,
			read,
			onChange: (outcomes) => seen.push(outcomes.map((item) => item.status)),
			signal: new AbortController().signal
		});
		await vi.runAllTimersAsync();
		await done;
		expect(seen).toEqual([
			['published', 'scheduled'],
			['published', 'published']
		]);
	});

	it('reads again after a missed read', async () => {
		const read = vi
			.fn<() => Promise<DeliveryOutcome[]>>()
			.mockRejectedValueOnce(new Error('offline'))
			.mockResolvedValueOnce([outcome('a', 'published')]);
		const onChange = vi.fn();
		const done = followDelivery({
			outcomes: [outcome('a', 'scheduled')],
			read,
			onChange,
			signal: new AbortController().signal
		});
		await vi.runAllTimersAsync();
		await done;
		expect(onChange).toHaveBeenCalledExactlyOnceWith([outcome('a', 'published')]);
	});

	it('still finds the outcome of a video its network checks for half an hour', async () => {
		const start = Date.now();
		const read = vi.fn(async () => [
			outcome('a', Date.now() - start < 30 * 60_000 ? 'publishing' : 'published')
		]);
		const seen: string[] = [];
		const done = followDelivery({
			outcomes: [outcome('a', 'publishing')],
			read,
			onChange: ([first]) => seen.push(first.status),
			signal: new AbortController().signal
		});
		await vi.runAllTimersAsync();
		await done;
		expect(seen.at(-1)).toBe('published');
		// Often at first, then once a minute.
		expect(read.mock.calls.length).toBeLessThan(70);
	});

	it('stops when the author moves on', async () => {
		const read = vi.fn(async () => [outcome('a', 'published')]);
		const controller = new AbortController();
		const done = followDelivery({
			outcomes: [outcome('a', 'scheduled')],
			read,
			onChange: vi.fn(),
			signal: controller.signal
		});
		controller.abort();
		await done;
		expect(read).not.toHaveBeenCalled();
	});
});
