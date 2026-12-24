import { describe, expect, it } from 'vitest';
import { composerModalTarget, describesPost } from './composer-modal.ts';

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
			composerModalTarget('/publications/[id]', { route: { id: '/' }, params: {} })
		).toBeNull();
		expect(
			composerModalTarget('/analytics', { route: { id: '/analytics' }, params: {} })
		).toBeNull();
		expect(composerModalTarget('/publications', null)).toBeNull();
	});
});

it.each([
	['a chosen time', 'date=2026-12-24&time=10%3A00', true],
	['a channel', 'account_ids=a1', true],
	['a file', 'media_id=m1', true],
	['a draft from a public tool', 'tool_draft=token', true],
	['nothing', '', false],
	['only a workspace', 'workspace_id=w1', false],
	['a return from signing in again', 'reauth=1', false]
])('an address with %s opens the composer: %#', (_name, search, expected) => {
	expect(describesPost(new URLSearchParams(search))).toBe(expected);
});
