import { isHostedApp } from './hosted.ts';

/** Where people ask for help: customers write to us, a server of one's own asks on GitHub. */
export const SUPPORT_URL = isHostedApp()
	? 'mailto:support@postmovo.com'
	: 'https://github.com/crazyniu/postmovo/issues';

/** Opens it from a menu: the mail program, or GitHub beside the app. */
export function openSupport(): void {
	if (SUPPORT_URL.startsWith('mailto:')) globalThis.location.href = SUPPORT_URL;
	else globalThis.open(SUPPORT_URL, '_blank', 'noopener');
}
