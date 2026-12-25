import { afterEach, expect, it } from 'vitest';
import { closeChannels, closedChannels } from './strip-closed.ts';

const day = 24 * 60 * 60_000;
const now = Date.parse('2026-12-24T12:00:00Z');

afterEach(() => localStorage.clear());

it('keeps signed-out channels closed for a week in their workspace', () => {
	closeChannels('north', ['a', 'b'], now);
	expect(closedChannels('north', ['a', 'b', 'c'], now + 6 * day)).toEqual(['a', 'b']);
	expect(closedChannels('south', ['a'], now)).toEqual([]);
	expect(closedChannels('north', ['a', 'b'], now + 7 * day)).toEqual([]);
});

it('tells again about a channel that was mended and broke once more', () => {
	closeChannels('north', ['a', 'b'], now);
	expect(closedChannels('north', ['b'], now + day)).toEqual(['b']);
	expect(closedChannels('north', ['a', 'b'], now + 2 * day)).toEqual(['b']);
});
