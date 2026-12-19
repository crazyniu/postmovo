import { describe, expect, it } from 'vitest';
import { composerModalTarget } from './composer-modal.ts';

describe('composerModalTarget', () => {
	it('opens a new post or an edit over another page', () => {
		expect(composerModalTarget('/publications', { route: { id: '/' }, params: {} })).toEqual({
			kind: 'new'
		});
		expect(
			composerModalTarget('/calendar', {
				route: { id: '/publications/[id]' },
				params: { id: 'p1' }
			})
		).toEqual({ kind: 'edit', id: 'p1' });
	});

	it('leaves the full-page composer and other shallow URLs alone', () => {
		expect(
			composerModalTarget('/', { route: { id: '/publications/[id]' }, params: { id: 'p1' } })
		).toBeNull();
		expect(
			composerModalTarget('/publications/[id]', { route: { id: '/' }, params: {} })
		).toBeNull();
		expect(
			composerModalTarget('/analytics', { route: { id: '/analytics' }, params: {} })
		).toBeNull();
		expect(composerModalTarget('/publications', null)).toBeNull();
	});
});
