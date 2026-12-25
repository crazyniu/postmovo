import { describe, expect, it } from 'vitest';
import { m } from '#lib/paraglide/messages.js';
import { givesNoNumbers, missingNumbers } from './missing-numbers.ts';

const reel = { platform: 'instagram', delivery_mode: 'automatic' as const };
const because = (
	report:
		| {
				status: string;
				error_code?: string;
				metrics?: Record<string, number>;
				collected_at?: string;
		  }
		| undefined,
	rendition: Parameters<typeof missingNumbers>[0] = reel
) => missingNumbers(rendition, 'Acme', report && { metrics: {}, ...report });

describe('missingNumbers', () => {
	it('says nothing while the numbers are there or not read yet', () => {
		expect(because(undefined)).toBeNull();
		expect(because({ status: 'ok', metrics: { views: 0 } })).toBeNull();
		// The last numbers stay when a later reading fails.
		expect(because({ status: 'failed', metrics: { views: 4 } })).toBeNull();
	});

	it('sends people to their connection only when that brings the numbers back', () => {
		const lost = because({ status: 'permission_required', error_code: 'missing_scope' });
		expect(lost).toEqual({
			text: m.postmovo_insights_take_reconnect({ channel: 'Acme' }),
			reconnect: true
		});
		const ours = because({ status: 'permission_required', error_code: 'feature_disabled' });
		expect(ours).toEqual({
			text: m.postmovo_numbers_none({ network: 'Instagram' }),
			reconnect: false
		});
	});

	it('tells a first reading from a failed one and from a network without numbers', () => {
		expect(because({ status: 'pending' })?.text).toBe(m.postmovo_numbers_first());
		expect(because({ status: 'rate_limited' })?.text).toBe(m.postmovo_numbers_later());
		expect(because({ status: 'unsupported' })?.text).toBe(
			m.postmovo_numbers_none({ network: 'Instagram' })
		);
		expect(because({ status: 'ok' })?.text).toBe(m.postmovo_post_no_numbers());
		expect(because({ status: 'pending', error_code: 'post_not_public' })?.text).toBe(
			m.postmovo_numbers_not_public({ network: 'Instagram' })
		);
	});

	it('gives up on a network only when no reading can bring numbers', () => {
		expect(givesNoNumbers({ status: 'unsupported' })).toBe(true);
		expect(givesNoNumbers({ status: 'permission_required', error_code: 'feature_disabled' })).toBe(
			true
		);
		expect(givesNoNumbers({ status: 'permission_required', error_code: 'missing_scope' })).toBe(
			false
		);
		expect(givesNoNumbers({ status: 'pending' })).toBe(false);
		expect(givesNoNumbers(undefined)).toBe(false);
	});

	it('knows a post its author sent by hand and one that is off its network', () => {
		const byHand = { ...reel, delivery_mode: 'reminder' as const };
		expect(because({ status: 'not_found' }, byHand)?.text).toBe(m.postmovo_numbers_by_you());
		const deleted = {
			...reel,
			network_deletion: { state: 'deleted' as const, supported: true, reconnect_required: false }
		};
		// The channel row says so already.
		expect(because({ status: 'not_found' }, deleted)).toBeNull();
		expect(because({ status: 'not_found', collected_at: '2026-12-20T08:00:00Z' })?.text).toBe(
			m.postmovo_off_network({ network: 'Instagram' })
		);
		// Never read: its network may not have found it yet.
		expect(because({ status: 'not_found' })?.text).toBe(m.postmovo_post_no_numbers());
	});
});
