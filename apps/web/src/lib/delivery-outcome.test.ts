import { describe, expect, it } from 'vitest';
import { deliveryOutcomeBucket, deliveryOutcomeSummary } from './delivery-outcome';

const rendition = (state: string | undefined, status = 'scheduled', recovery_action?: string) => ({
	status,
	delivery:
		state === undefined && recovery_action === undefined ? undefined : { state, recovery_action }
});

describe('deliveryOutcomeBucket', () => {
	it.each(['live', 'published', 'success'])('buckets %s as succeeded', (state) => {
		expect(deliveryOutcomeBucket(rendition(state))).toBe('succeeded');
	});

	it.each(['rejected', 'failed'])('buckets %s as failed', (state) => {
		expect(deliveryOutcomeBucket(rendition(state, 'failed'))).toBe('failed');
	});

	it.each(['scheduled', 'publishing'])(
		'forgets an older refusal while the channel is %s again',
		(status) => {
			expect(deliveryOutcomeBucket(rendition('rejected', status))).toBe('pending');
		}
	);

	it('buckets ambiguous and manual_resolution as manual', () => {
		expect(deliveryOutcomeBucket(rendition('ambiguous'))).toBe('manual');
		expect(deliveryOutcomeBucket(rendition('manual_resolution'))).toBe('manual');
	});

	it('leaves a video the network still processes, or hands to the person, out of the problems', () => {
		expect(deliveryOutcomeBucket(rendition('processing', 'publishing', 'reconcile'))).toBe(
			'pending'
		);
		expect(deliveryOutcomeBucket(rendition('awaiting_user', 'publishing', 'reconcile'))).toBe(
			'handed'
		);
	});

	it('buckets the manual_resolution recovery action as manual', () => {
		expect(deliveryOutcomeBucket(rendition('queued', 'scheduled', 'manual_resolution'))).toBe(
			'manual'
		);
	});

	it.each(['queued', 'submitted', 'processing', 'scheduled', undefined])(
		'buckets %s as pending',
		(state) => {
			expect(deliveryOutcomeBucket(rendition(state))).toBe('pending');
		}
	);

	it('waits for the next try of a failed channel', () => {
		const failed = rendition('rejected', 'failed', 'retry');
		expect(deliveryOutcomeBucket({ ...failed, error_retryable: true })).toBe('pending');
		expect(deliveryOutcomeBucket({ ...failed, error_retryable: false })).toBe('failed');
	});

	it('falls back to the rendition status when no delivery state is present', () => {
		expect(deliveryOutcomeBucket({ status: 'live' })).toBe('succeeded');
		expect(deliveryOutcomeBucket({ status: 'failed' })).toBe('failed');
	});
});

describe('deliveryOutcomeSummary', () => {
	it('counts every destination in exactly one bucket', () => {
		const summary = deliveryOutcomeSummary([
			rendition('live'),
			rendition('published'),
			rendition('rejected', 'failed'),
			rendition('ambiguous'),
			rendition('manual_resolution'),
			rendition('awaiting_user'),
			rendition('queued'),
			rendition('submitted'),
			rendition('processing')
		]);
		expect(summary).toEqual({
			succeeded: 2,
			handed: 1,
			pending: 3,
			failed: 1,
			manual: 2
		});
	});
});
