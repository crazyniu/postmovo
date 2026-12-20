import en from './messages/en/index';
import type { Messages } from './messages/en/index';
import { defaultLocale } from './locales';

// English ships with every page; another language is fetched only by its own pages.
const translations = import.meta.glob<{ default: Messages }>([
	'./messages/*/index.ts',
	'!./messages/en/index.ts'
]);

export async function loadMessages(code: string): Promise<Messages> {
	if (code === defaultLocale) return en;
	const load = translations[`./messages/${code}/index.ts`];
	return load ? (await load()).default : en;
}
