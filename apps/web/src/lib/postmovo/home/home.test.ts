import { describe, expect, it } from 'vitest';
import { greetingFor, hourInZone, nextSetupStep, upNextEntries, weekEndDay } from './home.ts';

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

	it('keeps a day’s posts and only its first open time', () => {
		const entries = [
			{ kind: 'slot', at: '09:00' },
			{ kind: 'post', at: '10:00' },
			{ kind: 'slot', at: '11:00' },
			{ kind: 'post', at: '12:00' },
			{ kind: 'post', at: '13:00' }
		];
		expect(upNextEntries(entries, 2).map((entry) => entry.at)).toEqual(['10:00', '12:00', '09:00']);
		expect(upNextEntries([{ kind: 'post', at: '10:00' }], 3)).toHaveLength(1);
	});

	it('names the last day of the week', () => {
		expect(weekEndDay('2026-12-14', 'en')).toBe('Sunday');
		expect(weekEndDay('2026-12-13', 'en')).toBe('Saturday');
	});
});
