import { expect, it } from 'vitest';
import { meterPercent, meterTone } from './meter.ts';

it('reads a limit as a bounded percentage with a tone', () => {
	expect(meterPercent(68, 30000)).toBe(0);
	expect(meterPercent(750, 1500)).toBe(50);
	expect(meterPercent(9000, 1500)).toBe(100);
	expect(meterPercent(5, 0)).toBe(0);
	expect(meterTone(100, 1500)).toBe('ok');
	expect(meterTone(1200, 1500)).toBe('near');
	expect(meterTone(1500, 1500)).toBe('full');
});
