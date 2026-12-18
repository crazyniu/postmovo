import { describe, expect, it } from 'vitest';
import { compactCount, countBefore, greetingFor, hourInZone, nextSetupStep } from './home.ts';

describe('home', () => {
	it('greets by the hour', () => {
		expect([4, 5, 11, 12, 17, 18, 23].map(greetingFor)).toEqual([
			'evening',
			'morning',
			'morning',
			'afternoon',
			'afternoon',
			'evening',
			'evening'
		]);
	});

	it('reads the hour in the workspace time zone', () => {
		const at = new Date('2026-12-18T01:30:00Z');
		expect(hourInZone(at, 'Asia/Taipei')).toBe(9);
		expect(hourInZone(at, 'America/New_York')).toBe(20);
	});

	it('opens the first step not done', () => {
		expect(nextSetupStep(new Set())).toBe('channel');
		expect(nextSetupStep(new Set(['channel', 'post']))).toBe('claude');
		expect(nextSetupStep(new Set(['channel', 'post', 'claude', 'times']))).toBeNull();
	});

	it('counts only the kind due before the end of the window', () => {
		const entries = [
			{ kind: 'post', at: '2026-12-18T09:00:00Z' },
			{ kind: 'slot', at: '2026-12-19T09:00:00Z' },
			{ kind: 'slot', at: '2026-12-26T09:00:00Z' }
		];
		const until = Date.parse('2026-12-25T00:00:00Z');
		expect(countBefore(entries, 'slot', until)).toBe(1);
		expect(countBefore(entries, 'post', until)).toBe(1);
	});

	it('shows a dash for metrics the platform did not measure', () => {
		expect(compactCount(8400, 3, 'en')).toBe('8.4K');
		expect(compactCount(0, 0, 'en')).toBe('–');
		expect(compactCount(undefined, undefined, 'en')).toBe('–');
	});
});
