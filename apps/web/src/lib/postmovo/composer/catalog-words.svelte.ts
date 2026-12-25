// PostMovo fork: the server describes each network's settings, notices and
// problems in English. These are the same words in the reader's language, keyed
// by the server's text and loaded only for that language. A text without a
// translation stays as the server wrote it.
import type { components } from '#lib/api/types.js';
import { getLocale } from '#lib/paraglide/runtime.js';
import { readWords, serverWords, translate } from '../server-words.ts';

type Capability = components['schemas']['ResolvedAccountCapability'];
type Setting = components['schemas']['SettingDefinition'];
type Option = { value: string; label: string };

const files = import.meta.glob<Record<string, string>>('./catalog-words/*.json', {
	import: 'default'
});

let known = $state.raw(readWords({}));
let loading: Promise<void> | undefined;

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
	const words = translate(text, known);
	// Why a network could not be asked is said in the same words as why a post failed.
	return words === text ? serverWords(text) : words;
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

/** A format under its network's name: "Instagram Reel" is "Reel" there. */
export function formatWords(network: string, label: string): string {
	const own = label.startsWith(`${network} `) ? label.slice(network.length + 1) : label;
	return catalogWords(own.charAt(0).toUpperCase() + own.slice(1));
}

/** One channel's settings, notices and problems in the reader's language. */
export function localizeCapability(capability: Capability): Capability {
	return {
		...capability,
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
