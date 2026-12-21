import { describe, expect, it } from 'vitest';
import { landingPath, parseLandingPage, parseTimeFormat, timeLocaleTag } from './personal.ts';

describe('timeLocaleTag', () => {
	const at = new Date(Date.UTC(2026, 0, 1, 15, 5));
	const time = (tag: string) =>
		at.toLocaleTimeString(tag, { hour: 'numeric', minute: '2-digit', timeZone: 'UTC' });

	it('leaves the locale alone on automatic', () => {
		expect(timeLocaleTag('en-US', 'auto')).toBe('en-US');
	});
	it('formats in the chosen clock', () => {
		expect(time(timeLocaleTag('en-US', '24'))).toBe('15:05');
		expect(time(timeLocaleTag('de-DE', '12'))).toMatch(/^3:05/);
	});
	it('keeps Unicode options a tag already has', () => {
		const tag = timeLocaleTag('ar-u-nu-latn', '24');
		expect(tag).toBe('ar-u-nu-latn-hc-h23');
		expect(time(tag)).toBe('15:05');
	});
});

describe('stored preferences', () => {
	it('falls back when nothing valid is stored', () => {
		expect(parseTimeFormat(null)).toBe('auto');
		expect(parseTimeFormat('25')).toBe('auto');
		expect(parseTimeFormat('24')).toBe('24');
		expect(parseLandingPage('settings')).toBe('home');
		expect(parseLandingPage('publish')).toBe('publish');
	});
	it('opens Publish on its page and everything else on Home', () => {
		expect(landingPath('publish')).toBe('/calendar');
		expect(landingPath('home')).toBe('/home');
		expect(landingPath('compose')).toBe('/home');
	});
});
