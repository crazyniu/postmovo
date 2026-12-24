import { describe, expect, it } from 'vitest';
import { approvedWords, keepsItsTime } from './approved-send.ts';

const now = Date.parse('2026-12-24T10:00:00Z');
const ahead = '2026-12-25T10:00:00Z';
const passed = '2026-12-24T09:59:00Z';

describe('keepsItsTime', () => {
	it.each([
		['a time ahead', { scheduled_at: ahead, renditions: [{}] }, true],
		['no time', { renditions: [{}] }, false],
		['a time that has passed', { scheduled_at: passed, renditions: [{}] }, false],
		[
			'one channel whose own time has passed',
			{ scheduled_at: ahead, renditions: [{}, { schedule_override: passed }] },
			false
		],
		[
			'channels with times of their own ahead',
			{ scheduled_at: ahead, renditions: [{ schedule_override: ahead }] },
			true
		]
	])('%s', (_, post, keeps) => {
		expect(keepsItsTime(post, now)).toBe(keeps);
	});
});

describe('approvedWords', () => {
	it('says when the post goes out', () => {
		expect(approvedWords({ scheduled_at: ahead })).toMatch(/^Approved\. It goes out on .*Dec 25/);
	});
	it('says why the post stays a draft', () => {
		// Other tests load word lists into the same process, so this is a sentence in none of them.
		expect(approvedWords({ problem: 'The moon is in the way.' })).toBe(
			'Approved, but not scheduled. The moon is in the way.'
		);
	});
});
