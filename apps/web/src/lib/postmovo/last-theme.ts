import type { ResolvedTheme, ResolvedThemeScheme } from '@openpost/query-catalog';
import { readLocalStorage, writeLocalStorage } from '#lib/safe-storage.ts';

// PostMovo fork: the theme the app showed last on this device. A reload starts with it, so a
// workspace with its own color does not show the default one until the server has answered and the
// theme runtime has checked the theme, its fonts and its icons.

const storageKey = 'postmovo.last-theme';
const themeAttribute = 'data-theme-';

/** What the theme runtime wrote on the document: ready to show without the runtime. */
type Look = { variables: [string, string][]; attributes: [string, string][] };

export type LastTheme = {
	workspaceId: string;
	scheme: ResolvedThemeScheme;
	theme: ResolvedTheme;
	look: Look;
};

type ThemeRoot = Pick<HTMLElement, 'style' | 'attributes' | 'getAttribute' | 'setAttribute'>;

/** Stores the theme once the runtime shows exactly it: no preview and no fallback. */
export function rememberTheme(
	workspaceId: string,
	scheme: ResolvedThemeScheme,
	theme: ResolvedTheme,
	root: ThemeRoot
): void {
	const shown =
		root.getAttribute('data-theme-id') === theme.id &&
		root.getAttribute('data-theme-revision') === theme.revision &&
		root.getAttribute('data-theme-scheme') === theme.scheme &&
		root.getAttribute('data-theme-fallback') === null;
	if (!shown) return;
	const look: Look = {
		variables: [...root.style]
			.filter((name) => name.startsWith('--'))
			.map((name) => [name, root.style.getPropertyValue(name)]),
		attributes: [...root.attributes]
			.filter(({ name }) => name.startsWith(themeAttribute))
			.map(({ name, value }) => [name, value])
	};
	const last: LastTheme = { workspaceId, scheme, theme, look };
	writeLocalStorage(storageKey, JSON.stringify(last));
}

/** The remembered theme, if it belongs to this workspace and scheme and still looks whole. */
export function recallTheme(workspaceId: string, scheme: ResolvedThemeScheme): LastTheme | null {
	try {
		// SAFETY: the checks below cover what is read before the theme runtime's own validation.
		const last = JSON.parse(readLocalStorage(storageKey) ?? 'null') as Partial<LastTheme> | null;
		if (last?.workspaceId !== workspaceId || last.scheme !== scheme) return null;
		const { theme, look } = last;
		if (!theme?.id || !theme.manifest) return null;
		if (!Array.isArray(theme.fonts) || !Array.isArray(theme.assets)) return null;
		if (!Array.isArray(look?.variables) || !Array.isArray(look.attributes)) return null;
		return { workspaceId, scheme, theme, look };
	} catch {
		return null;
	}
}

/** Shows the remembered look at once; the runtime then applies the same theme over it. */
export function showLook({ look }: LastTheme, root: ThemeRoot): void {
	for (const [name, value] of look.variables) {
		if (name.startsWith('--')) root.style.setProperty(name, value);
	}
	for (const [name, value] of look.attributes) {
		if (name.startsWith(themeAttribute)) root.setAttribute(name, value);
	}
}
