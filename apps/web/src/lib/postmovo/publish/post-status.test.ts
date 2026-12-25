import { describe, expect, it } from 'vitest';
import { postStates, statusesFromURL } from './post-status.ts';

const states = (post: Parameters<typeof postStates>[0]) => [...postStates(post)];

describe('postStates', () => {
	it('puts a post under each state its networks are in', () => {
		expect(
			states({
				status: 'failed',
				renditions: [{ status: 'published' }, { status: 'failed' }, { status: 'scheduled' }]
			})
		).toEqual(['partly', 'published', 'failed', 'scheduled']);
	});
	it('calls a post partly published only once a network has refused it', () => {
		const partly = (failed: { status: string; error_retryable?: boolean }) =>
			states({ status: 'failed', renditions: [{ status: 'published' }, failed] }).includes(
				'partly'
			);
		expect(partly({ status: 'failed' })).toBe(true);
		expect(partly({ status: 'failed', error_retryable: true })).toBe(false);
		expect(partly({ status: 'scheduled' })).toBe(false);
	});
	it('counts a failure that goes out again as planned, and leaves a dismissed one out', () => {
		expect(
			states({ status: 'failed', renditions: [{ status: 'failed', error_retryable: true }] })
		).toEqual(['scheduled']);
		expect(
			states({
				status: 'failed',
				failure_dismissed_at: '2026-12-01T00:00:00Z',
				renditions: [{ status: 'failed' }]
			})
		).toEqual([]);
	});
	it('finds what waits for approval among drafts and planned videos', () => {
		expect(states({ status: 'draft', review_state: 'pending' })).toEqual(['draft', 'approval']);
		expect(states({ status: 'draft', review_state: 'approved' })).toEqual(['draft']);
		expect(
			states({
				status: 'scheduled',
				renditions: [{ status: 'scheduled', awaiting_approval: true }]
			})
		).toEqual(['scheduled', 'approval']);
	});
	it('looks only at the destinations the page shows', () => {
		const post = {
			status: 'scheduled',
			renditions: [
				{ status: 'published', id: 'a' },
				{ status: 'scheduled', id: 'b' }
			]
		};
		expect([...postStates(post, (destination) => destination.id === 'a')]).toEqual(['published']);
	});
});

describe('statusesFromURL', () => {
	const from = (query: string) => statusesFromURL(new URL(`https://x.test/publications${query}`));
	it('reads the filter and the addresses of the former tabs', () => {
		expect(from('')).toEqual([]);
		expect(from('?status=failed,draft')).toEqual(['draft', 'failed']);
		expect(from('?tab=sent')).toEqual(['published', 'failed']);
		expect(from('?tab=approvals')).toEqual(['approval']);
		expect(from('?posts=queued')).toEqual(['scheduled']);
		expect(from('?status=nonsense')).toEqual([]);
	});
});
