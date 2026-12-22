import { describe, expect, it } from 'vitest';
import {
	greetingFor,
	hourInZone,
	startFinishedKey,
	startProgress,
	startSteps,
	upNextEntries
} from './home.ts';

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

	it('names the first open step as the next one', () => {
		const steps = startSteps({ ready: true, channels: 2, posts: 0, agents: 0 });
		expect(steps).toEqual([
			{ id: 'channels', done: true, next: false },
			{ id: 'post', done: false, next: true },
			{ id: 'agent', done: false, next: false }
		]);
		expect(startProgress(steps)).toEqual({ done: 1, total: 3, percent: 33, complete: false });
	});

	it('keeps the order when a later step is done first', () => {
		const steps = startSteps({ ready: true, channels: 0, posts: 0, agents: 1 });
		expect(steps.map((step) => [step.id, step.done, step.next])).toEqual([
			['channels', false, true],
			['post', false, false],
			['agent', true, false]
		]);
	});

	it('names no next step while the counts are loading or when all are done', () => {
		expect(
			startSteps({ ready: false, channels: 0, posts: 0, agents: 0 }).some((step) => step.next)
		).toBe(false);
		const done = startSteps({ ready: true, channels: 1, posts: 3, agents: 1 });
		expect(done.some((step) => step.next)).toBe(false);
		expect(startProgress(done)).toEqual({ done: 3, total: 3, percent: 100, complete: true });
	});

	it('remembers a hidden guide per workspace', () => {
		expect(startFinishedKey('w1')).toBe('postmovo.home.start.hidden.w1');
		expect(startFinishedKey('w2')).not.toBe(startFinishedKey('w1'));
	});
});
