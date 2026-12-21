import { describe, expect, it } from 'vitest';
import { viewTimeZone, zoneCity } from './time-zone.ts';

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
});
