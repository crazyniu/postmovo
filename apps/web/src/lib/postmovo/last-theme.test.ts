import { resolveDefaultTheme } from '@openpost/ui/themes/default-theme';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { recallTheme, rememberTheme, showLook } from './last-theme.ts';

const stored = new Map<string, string>();
const theme = resolveDefaultTheme('light');

beforeEach(() => {
	stored.clear();
	vi.stubGlobal('localStorage', {
		getItem: (key: string) => stored.get(key) ?? null,
		setItem: (key: string, value: string) => void stored.set(key, value)
	});
	return () => vi.unstubAllGlobals();
});

/** The parts of the document element the theme runtime writes to. */
function rootWith(variables: Record<string, string>, attributes: Record<string, string>) {
	const styles = new Map(Object.entries(variables));
	const attrs = new Map(Object.entries(attributes));
	return {
		style: {
			[Symbol.iterator]: () => styles.keys(),
			getPropertyValue: (name: string) => styles.get(name) ?? '',
			setProperty: (name: string, value: string) => void styles.set(name, value)
		},
		get attributes() {
			return [...attrs].map(([name, value]) => ({ name, value }));
		},
		getAttribute: (name: string) => attrs.get(name) ?? null,
		setAttribute: (name: string, value: string) => void attrs.set(name, value),
		written: () => ({
			variables: Object.fromEntries(styles),
			attributes: Object.fromEntries(attrs)
		})
	};
}

function shownRoot(extra: Record<string, string> = {}) {
	return rootWith(
		{ '--primary': 'red', color: 'black' },
		{
			lang: 'en',
			'data-theme-id': theme.id,
			'data-theme-revision': theme.revision,
			'data-theme-scheme': theme.scheme,
			...extra
		}
	);
}

describe('last theme', () => {
	it('shows the remembered look again, and only what the theme runtime wrote', () => {
		// @ts-expect-error The fake has only the members this module uses.
		rememberTheme('w1', 'light', theme, shownRoot());
		const last = recallTheme('w1', 'light');
		expect(last?.theme).toEqual(theme);

		const root = rootWith({}, {});
		// @ts-expect-error The fake has only the members this module uses.
		if (last) showLook(last, root);
		expect(root.written()).toEqual({
			variables: { '--primary': 'red' },
			attributes: {
				'data-theme-id': theme.id,
				'data-theme-revision': theme.revision,
				'data-theme-scheme': theme.scheme
			}
		});
	});

	it('belongs to one workspace and one scheme', () => {
		// @ts-expect-error The fake has only the members this module uses.
		rememberTheme('w1', 'light', theme, shownRoot());
		expect(recallTheme('w2', 'light')).toBeNull();
		expect(recallTheme('w1', 'dark')).toBeNull();
	});

	it('does not remember a preview or a fallback', () => {
		// @ts-expect-error The fake has only the members this module uses.
		rememberTheme('w1', 'light', theme, shownRoot({ 'data-theme-id': 'another' }));
		// @ts-expect-error The fake has only the members this module uses.
		rememberTheme('w1', 'light', theme, shownRoot({ 'data-theme-fallback': 'resource-failed' }));
		expect(recallTheme('w1', 'light')).toBeNull();
	});

	it('ignores a broken or incomplete copy', () => {
		stored.set('postmovo.last-theme', '{');
		expect(recallTheme('w1', 'light')).toBeNull();
		stored.set(
			'postmovo.last-theme',
			JSON.stringify({ workspaceId: 'w1', scheme: 'light', theme })
		);
		expect(recallTheme('w1', 'light')).toBeNull();
	});
});
