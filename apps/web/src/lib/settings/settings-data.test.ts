import { describe, expect, it, vi } from 'vitest';
import { getTimezoneLabel, usernameProblem } from './settings-data';

describe('usernameProblem', () => {
	it('accepts what the server accepts after normalizing case and a leading @', () => {
		expect(usernameProblem('@Rodrigo_Dias-2')).toBeNull();
		expect(usernameProblem('abc')).toBeNull();
	});

	it('names the rule a rejected username breaks', () => {
		expect(usernameProblem('ab')).toBe('length');
		expect(usernameProblem('a'.repeat(31))).toBe('length');
		expect(usernameProblem('bad name!!')).toBe('pattern');
		expect(usernameProblem('-edge')).toBe('pattern');
		expect(usernameProblem('Settings')).toBe('reserved');
	});
});

describe('getTimezoneLabel', () => {
	it("names a zone by today's offset, not that of 1970", () => {
		// Portugal used Central European Time from 1966 to 1976.
		vi.useFakeTimers({ now: new Date('2026-01-15T12:00:00Z') });
		expect(getTimezoneLabel('Europe/Lisbon', 'en')).toMatch(/^Lisbon \(GMT(\+0)?\)$/);
		expect(getTimezoneLabel('Asia/Taipei', 'en')).toBe('Taipei (GMT+8)');
		vi.useRealTimers();
	});
});
