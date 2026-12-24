import { describe, expect, it } from 'vitest';
import { viewTimeZone, zoneCity, zoneElsewhere } from './time-zone.ts';

describe('Publish time zone', () => {
	it('names a zone by its city', () => {
		expect(zoneCity('Asia/Taipei')).toBe('Taipei');
		expect(zoneCity('America/Argentina/Buenos_Aires')).toBe('Buenos Aires');
		expect(zoneCity('UTC')).toBe('UTC');
	});

	it('shows the stored zone only while it is a real one', () => {
		expect(viewTimeZone(null, 'Asia/Taipei')).toBe('Asia/Taipei');
		expect(viewTimeZone('', 'Asia/Taipei')).toBe('Asia/Taipei');
		expect(viewTimeZone('Europe/Berlin', 'Asia/Taipei')).toBe('Europe/Berlin');
		expect(viewTimeZone('Mars/Olympus', 'Asia/Taipei')).toBe('Asia/Taipei');
	});

	it('names another zone only when its clock differs at that moment', () => {
		const at = '2026-12-25T07:00:00Z';
		expect(zoneElsewhere(at, 'Asia/Taipei', ['Asia/Shanghai'])).toBe('');
		expect(zoneElsewhere(at, 'Asia/Taipei', ['Asia/Taipei', 'Europe/Berlin'])).toBe(
			'Europe/Berlin'
		);
		// London leaves UTC in summer only.
		expect(zoneElsewhere(at, 'UTC', ['Europe/London'])).toBe('');
		expect(zoneElsewhere('2026-07-25T07:00:00Z', 'UTC', ['Europe/London'])).toBe('Europe/London');
		expect(zoneElsewhere(at, 'UTC', ['Mars/Olympus'])).toBe('');
	});
});
