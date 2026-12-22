import type { ResolvedTheme, ResolvedThemeScheme } from '@openpost/query-catalog';
import { readLocalStorage, writeLocalStorage } from '#lib/safe-storage.ts';

// PostMovo fork: the theme the app showed last on this device. A reload starts with it, so a
// workspace with its own color does not show the default one until the server answers.

const storageKey = 'postmovo.last-theme';

type LastTheme = { workspaceId: string; scheme: ResolvedThemeScheme; theme: ResolvedTheme };

export function rememberTheme(
	workspaceId: string,
	scheme: ResolvedThemeScheme,
	theme: ResolvedTheme
): void {
	const last: LastTheme = { workspaceId, scheme, theme };
	writeLocalStorage(storageKey, JSON.stringify(last));
}

/** The remembered theme, if it belongs to this workspace and scheme and still looks whole. */
export function recallTheme(
	workspaceId: string,
	scheme: ResolvedThemeScheme
): ResolvedTheme | null {
	try {
		// SAFETY: the checks below cover what the theme runtime reads before its own validation.
		const last = JSON.parse(readLocalStorage(storageKey) ?? 'null') as Partial<LastTheme> | null;
		if (last?.workspaceId !== workspaceId || last.scheme !== scheme) return null;
		const theme = last.theme;
		const whole =
			theme?.id && theme.manifest && Array.isArray(theme.fonts) && Array.isArray(theme.assets);
		return whole ? theme : null;
	} catch {
		return null;
	}
}
