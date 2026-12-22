// PostMovo fork: the server describes each network's settings, notices and
// problems in English. These are the same words in the reader's language, keyed
// by the server's text and loaded only for that language. A text without a
// translation stays as the server wrote it.
import type { components } from '#lib/api/types.js';
import { getLocale } from '#lib/paraglide/runtime.js';

type Capability = components['schemas']['ResolvedAccountCapability'];
type Setting = components['schemas']['SettingDefinition'];
type Option = { value: string; label: string };
type Words = { exact: Map<string, string>; patterns: { match: RegExp; words: string }[] };

const files = import.meta.glob<Record<string, string>>('./catalog-words/*.json', {
	import: 'default'
});

let known = $state.raw<Words>({ exact: new Map(), patterns: [] });
let loading: Promise<void> | undefined;

/**
 * Splits the word list into plain texts and texts with a value in them, "over the %d limit".
 * Those are tried in order, so the list has the more specific ones first.
 */
export function readWords(words: Record<string, string>): Words {
	const result: Words = { exact: new Map(), patterns: [] };
	for (const [text, translated] of Object.entries(words)) {
		if (!text.includes('%')) {
			result.exact.set(text, translated);
			continue;
		}
		const source = text
			.split(/%(?:\.\d+)?[dsfv]/)
			.map((part) => part.replaceAll(/[.*+?^${}()|[\]\\]/g, String.raw`\$&`))
			.join('(.+?)');
		result.patterns.push({ match: new RegExp(`^${source}$`), words: translated });
	}
	return result;
}

export function translate(text: string, words: Words): string {
	const exact = words.exact.get(text);
	if (exact) return exact;
	for (const { match, words: translated } of words.patterns) {
		const values = match.exec(text)?.slice(1);
		// A value can be a word of its own, such as the "photo" in "Your photo will …".
		if (values)
			return translated.replaceAll(/\$(\d)/g, (_, index: string) => {
				const value = values[Number(index) - 1] ?? '';
				return words.exact.get(value) ?? value;
			});
	}
	return text;
}

/** Loads the reader's words once; a failed download leaves the server's English. */
export function loadCatalogWords(): Promise<void> {
	const load = files[`./catalog-words/${getLocale()}.json`];
	loading ??= load
		? load().then(
				(words) => {
					known = readWords(words);
				},
				() => undefined
			)
		: Promise.resolve();
	return loading;
}

export function catalogWords(text: string): string {
	return translate(text, known);
}

const optional = (text: string | undefined) => (text ? catalogWords(text) : text);

function localizeSetting(setting: Setting): Setting {
	return {
		...setting,
		label: catalogWords(setting.label),
		help: optional(setting.help),
		unavailable_reason: optional(setting.unavailable_reason),
		disabled_reason: optional(setting.disabled_reason),
		requires_any_of_message: optional(setting.requires_any_of_message),
		option_rules: setting.option_rules?.map((rule) => ({
			...rule,
			reason: catalogWords(rule.reason)
		}))
	};
}

/** One channel's settings, notices and problems in the reader's language. */
export function localizeCapability(capability: Capability): Capability {
	return {
		...capability,
		available_formats:
			capability.available_formats?.map((format) => ({
				...format,
				label: catalogWords(format.label)
			})) ?? null,
		settings: capability.settings?.map(localizeSetting),
		setting_groups:
			capability.setting_groups?.map((group) => ({
				...group,
				settings: group.settings?.map(localizeSetting) ?? null
			})) ?? null,
		notices: capability.notices?.map((notice) => ({
			...notice,
			text: catalogWords(notice.text),
			links: notice.links?.map((link) => ({ ...link, label: catalogWords(link.label) }))
		})),
		issues:
			capability.issues?.map((issue) => ({ ...issue, message: catalogWords(issue.message) })) ??
			null
	};
}

// Lists the network defines for everyone. Names people chose, such as boards
// and playlists, stay as they are.
const networkLists = new Set(['tiktok_privacy_levels', 'youtube_categories', 'peertube_licences']);

export function localizeOptions<O extends Option>(source: string, options: O[]): O[] {
	if (!networkLists.has(source)) return options;
	return options.map((option) => ({ ...option, label: catalogWords(option.label) }));
}
