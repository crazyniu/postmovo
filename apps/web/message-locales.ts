import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { compile } from '@inlang/paraglide-js';
import type { Plugin } from 'vite';
import project from './project.inlang/settings.json' with { type: 'json' };

// Paraglide puts every language of a message into the message, so a page downloaded its texts in
// fifteen languages. In the browser build a message keeps English only, and the visitor's language
// comes as one file before the app starts (`lib/postmovo/translations.ts`). English is also what a
// message without a translation shows, as before.

const messageModule = /[\\/]paraglide[\\/]messages[\\/](?!_index\.js)[^\\/]+\.js$/u;
const loaderModule = /[\\/]lib[\\/]postmovo[\\/]translations\.ts$/u;
const catalogDirectory = fileURLToPath(
	new URL('node_modules/.cache/postmovo-locales', import.meta.url)
);

// Paraglide shortens the name of the first parameter in messages that use it.
const signature = /\(\((\w+)(?: = \{\})?, options = \{\}\) => \{$/mu;
const localeChoice = 'const locale = experimentalStaticLocale ?? options.locale ?? getLocale()\n';
// A translation with line breaks spans several lines, up to the next branch or the last return.
const localeBranch =
	/^\tif \(locale === "([\w-]+)"\) return [\s\S]*?\n(?=\tif \(locale === "|\treturn )/gmu;
const emptyCatalogs = 'const catalogs: Catalogs = {};';
const untranslated = /^export \{ \w+ \} from "\.\/[\w-]+\.js"$/gmu;

/** A message module that asks for the visitor's language first and holds only English itself. */
export function englishOnly(code: string, languages: number): string {
	const names = [...code.matchAll(/^export const (\w+) =/gmu)].map(([, name]) => name);
	const branches = code.match(localeBranch)?.length ?? 0;
	const [name] = names;
	const inputs = signature.exec(code)?.[1];
	if (
		!name ||
		names.length !== 1 ||
		!inputs ||
		!code.includes(localeChoice) ||
		branches !== languages
	) {
		throw new Error('Paraglide changed its message modules; update apps/web/message-locales.ts.');
	}
	return `import { translation } from '../../postmovo/translations.ts';\n${code
		.replace(
			localeChoice,
			`const translated = translation(options.locale ?? getLocale(), "${name}")\n\tif (translated) return translated(${inputs})\n`
		)
		.replace(localeBranch, '')}`;
}

/** A language file without the messages it only repeats from English. */
export function ownMessages(code: string): string {
	return code.replace(untranslated, '');
}

/** The loader with one import for each language file. */
export function withCatalogs(code: string, files: ReadonlyMap<string, string>): string {
	if (!code.includes(emptyCatalogs)) {
		throw new Error('translations.ts has no empty catalog list to fill in.');
	}
	const imports = [...files].map(
		([locale, file]) => `${JSON.stringify(locale)}: () => import(${JSON.stringify(file)})`
	);
	return code.replace(emptyCatalogs, `const catalogs: Catalogs = { ${imports.join(', ')} };`);
}

export function messageLocales(): Plugin {
	const files = new Map(
		project.locales
			.filter((locale) => locale !== project.baseLocale)
			.map((locale) => [locale, path.join(catalogDirectory, 'messages', `${locale}.js`)])
	);
	const catalogs = new Set(files.values());
	return {
		name: 'postmovo-message-locales',
		apply: 'build',
		enforce: 'pre',
		applyToEnvironment: (environment) => environment.name === 'client',
		async buildStart() {
			await compile({
				project: './project.inlang',
				outdir: catalogDirectory,
				outputStructure: 'locale-modules',
				emitTsDeclarations: false
			});
		},
		transform(code, id) {
			const file = id.split('?')[0] ?? id;
			if (catalogs.has(file)) return { code: ownMessages(code), map: null };
			if (loaderModule.test(file)) return { code: withCatalogs(code, files), map: null };
			if (messageModule.test(file)) return { code: englishOnly(code, files.size), map: null };
			return null;
		}
	};
}
