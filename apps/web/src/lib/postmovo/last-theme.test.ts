import { resolveDefaultTheme } from '@openpost/ui/themes/default-theme';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { recallTheme, rememberTheme } from './last-theme.ts';

const stored = new Map<string, string>();

beforeEach(() => {
	stored.clear();
	vi.stubGlobal('localStorage', {
		getItem: (key: string) => stored.get(key) ?? null,
		setItem: (key: string, value: string) => void stored.set(key, value)
	});
	return () => vi.unstubAllGlobals();
});

const theme = resolveDefaultTheme('light');

describe('last theme', () => {
	it('returns the theme of the same workspace and scheme only', () => {
		rememberTheme('w1', 'light', theme);
		expect(recallTheme('w1', 'light')).toEqual(theme);
		expect(recallTheme('w2', 'light')).toBeNull();
		expect(recallTheme('w1', 'dark')).toBeNull();
	});

	it('ignores a broken or incomplete copy', () => {
		stored.set('postmovo.last-theme', '{');
		expect(recallTheme('w1', 'light')).toBeNull();
		stored.set(
			'postmovo.last-theme',
			JSON.stringify({ workspaceId: 'w1', scheme: 'light', theme: { id: theme.id } })
		);
		expect(recallTheme('w1', 'light')).toBeNull();
	});
});
