import { beforeEach, expect, it, vi } from 'vitest';
import { rememberAccounts, usualAccounts } from './usual-accounts.ts';

beforeEach(() => {
	const stored = new Map<string, string>();
	vi.stubGlobal('localStorage', {
		getItem: (key: string) => stored.get(key) ?? null,
		setItem: (key: string, value: string) => stored.set(key, value)
	});
});

it('starts a post with the accounts of the last one, and never with all', () => {
	expect(usualAccounts('ws-1', ['a', 'b', 'c'])).toEqual([]);
	rememberAccounts('ws-1', ['c', 'a', 'gone']);
	expect(usualAccounts('ws-1', ['a', 'b', 'c'])).toEqual(['a', 'c']);
	expect(usualAccounts('ws-2', ['a', 'b'])).toEqual([]);
});

it('takes the only account there is', () => {
	expect(usualAccounts('ws-1', ['a'])).toEqual(['a']);
});
