import { describe, expect, it } from 'vitest';
import { goingOut } from './going-out';

const now = Date.parse('2026-12-24T08:00:00Z');
const minutesAgo = (minutes: number) => new Date(now - minutes * 60_000).toISOString();

type Channel = NonNullable<Parameters<typeof goingOut>[0]['renditions']>[number];
function leaves(channel: Channel, times: { scheduled_at?: string; actual_run_at?: string } = {}) {
	const post = { updated_at: minutesAgo(600), renditions: [channel], ...times };
	return goingOut(post, now).length === 1;
}

describe('goingOut', () => {
	it('waits for a channel its network still works on', () => {
		expect(leaves({ status: 'publishing' })).toBe(true);
		expect(leaves({ status: 'publishing', delivery: { state: 'processing' } })).toBe(true);
	});

	it('has nothing to wait for once the outcome is known or a person has to act', () => {
		expect(leaves({ status: 'published' })).toBe(false);
		expect(leaves({ status: 'failed' })).toBe(false);
		expect(leaves({ status: 'publishing', delivery: { state: 'awaiting_user' } })).toBe(false);
		expect(leaves({ status: 'publishing', delivery: { state: 'manual_resolution' } })).toBe(false);
	});

	it('waits for a failed channel PostMovo tries again by itself', () => {
		expect(leaves({ status: 'failed', error_retryable: true })).toBe(true);
	});

	it('waits for a refused channel somebody sent once more', () => {
		const again = { status: 'scheduled', delivery: { state: 'rejected' } };
		expect(leaves(again, { actual_run_at: minutesAgo(1) })).toBe(true);
	});

	it('follows a planned post from its time on, not before', () => {
		expect(leaves({ status: 'scheduled' }, { scheduled_at: minutesAgo(1) })).toBe(true);
		expect(leaves({ status: 'scheduled' }, { scheduled_at: minutesAgo(-1) })).toBe(false);
		expect(leaves({ status: 'draft' }, { scheduled_at: minutesAgo(1) })).toBe(false);
	});

	it('goes by the time of a channel that has its own', () => {
		const later = { status: 'scheduled', schedule_override: minutesAgo(-240) };
		expect(leaves(later, { scheduled_at: minutesAgo(1), actual_run_at: minutesAgo(1) })).toBe(
			false
		);
	});

	it('follows a post shared now although it was planned for later', () => {
		const times = { scheduled_at: minutesAgo(-600), actual_run_at: minutesAgo(0) };
		expect(leaves({ status: 'scheduled' }, times)).toBe(true);
	});

	it('leaves a post alone that a paused queue holds back, until someone tries it again', () => {
		const held = { scheduled_at: minutesAgo(90), renditions: [{ status: 'scheduled' }] };
		expect(goingOut({ ...held, updated_at: minutesAgo(90) }, now)).toEqual([]);
		expect(goingOut({ ...held, updated_at: minutesAgo(0) }, now)).toHaveLength(1);
	});

	it('leaves out a channel a person posts by hand or still has to approve', () => {
		for (const waits of [{ delivery_mode: 'reminder' }, { awaiting_approval: true }]) {
			const channel = { status: 'scheduled', ...waits };
			expect(leaves(channel, { scheduled_at: minutesAgo(1) })).toBe(false);
		}
	});
});
