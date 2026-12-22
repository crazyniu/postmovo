// PostMovo fork: the visitor's language in the browser build, where the app's own files hold only
// English. `message-locales.ts` fills in `catalogs` and makes every message ask `translation` first.
// In development, tests and on the server the list stays empty and messages hold all languages.

type Catalog = Record<string, ((inputs: never) => string) | undefined>;
type Catalogs = Record<string, () => Promise<Catalog>>;

const catalogs: Catalogs = {};

let active: { locale: string; catalog: Catalog } | null = null;

export function translation(locale: string, message: string) {
	return active?.locale === locale ? active.catalog[message] : undefined;
}

/** Call before anything renders: a message read earlier is English. */
export async function loadTranslations(locale: string): Promise<void> {
	const load = catalogs[locale];
	if (load) active = { locale, catalog: await load() };
}
