import { describe, expect, it } from 'vitest';
import { orderedBy } from './channel-order.ts';

describe('orderedBy', () => {
	it('puts the ordered channels first and keeps the rest in their listed order', () => {
		const channels = [{ id: 'a' }, { id: 'b' }, { id: 'c' }, { id: 'd' }];
		expect(orderedBy(channels, ['c', 'a']).map(({ id }) => id)).toEqual(['c', 'a', 'b', 'd']);
	});
});
