import { afterEach, describe, expect, it } from 'vitest';
import { baseLocale, overwriteGetLocale } from './paraglide/runtime';
import { formatActivityTime, formatShortActivityTime } from './relative-time';

afterEach(() => overwriteGetLocale(() => baseLocale));

describe('the time of something that happened', () => {
	const now = Date.parse('2026-12-25T12:00:00Z');
	const ago = (minutes: number) => new Date(now - minutes * 60_000).toISOString();

	it('counts back within a day, in few letters where there is little room', () => {
		expect(formatActivityTime(ago(11), now)).toBe('11 minutes ago');
		expect(formatShortActivityTime(ago(11), now)).toBe('11m ago');
		expect(formatShortActivityTime(ago(180), now)).toBe('3h ago');
	});

	it('says "ago" in words where the shortest form of a language is a minus sign', () => {
		overwriteGetLocale(() => 'fr');
		expect(formatShortActivityTime(ago(180), now)).toMatch(/^il y a 3/);
		overwriteGetLocale(() => 'ru');
		expect(formatShortActivityTime(ago(180), now)).toMatch(/^3 .* назад$/);
	});

	it('names the day after that, without the clock where there is little room', () => {
		expect(formatActivityTime(ago(3 * 24 * 60), now)).toMatch(/^Dec 22, .*\d:\d\d/);
		expect(formatShortActivityTime(ago(3 * 24 * 60), now)).toBe('Dec 22');
		expect(formatShortActivityTime(ago(400 * 24 * 60), now)).toBe('Nov 20, 2025');
	});
});
