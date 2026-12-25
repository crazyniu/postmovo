// The chosen accounts of one network stand in one row of the composer. What is
// the same for all of them is set once; the rest is set for each account.
import type { SocialAccount } from '#lib/api/client.ts';
import type { components } from '#lib/api/types.js';
import type { ComposerSettings } from '#lib/components/compose/modes.ts';
import { getPlatformKey } from '#lib/utils.ts';
import { networkPlace } from '../channel-networks.ts';

type SettingDefinition = components['schemas']['SettingDefinition'];

export interface NetworkRow {
	/** The network, which also names the row. */
	id: string;
	accounts: SocialAccount[];
}

/** One row per network, in the order the networks are offered in. */
export function networkRows(selected: readonly SocialAccount[]): NetworkRow[] {
	const rows = new Map<string, SocialAccount[]>();
	for (const account of selected) {
		const id = getPlatformKey(account.platform);
		rows.set(id, [...(rows.get(id) ?? []), account]);
	}
	return [...rows]
		.map(([id, accounts]) => ({ id, accounts }))
		.sort((left, right) => networkPlace(left.id) - networkPlace(right.id));
}

/** What a row says about its accounts, once where it goes for several of them. */
export interface RowIssue {
	texts: string[];
	accounts: SocialAccount[];
}

export function joinRowIssues(
	accounts: readonly SocialAccount[],
	issuesOf: (account: SocialAccount) => readonly string[]
): RowIssue[] {
	const joined = new Map<string, RowIssue>();
	for (const account of accounts) {
		const texts = [...issuesOf(account)];
		if (!texts.length) continue;
		const key = JSON.stringify(texts);
		const same = joined.get(key);
		if (same) same.accounts.push(account);
		else joined.set(key, { texts, accounts: [account] });
	}
	return [...joined.values()];
}

/** What one account of a row can set, and what is set for it now. */
export interface AccountForm {
	id: string;
	settings: readonly SettingDefinition[];
	values: ComposerSettings;
	/** `source` is the post's file, also where the account has a smaller copy of it. */
	files: readonly { source: string; values: ComposerSettings }[];
}

/** Settings that only make sense together stay together. */
function familyOf(setting: SettingDefinition): string {
	const { key } = setting;
	if (setting.parent) return setting.parent;
	if (key === 'graduation_strategy') return 'is_trial_reel';
	if (key.startsWith('text_card')) return 'text_card';
	if (key.startsWith('poll_')) return 'poll';
	return key;
}

/**
 * A choice from an account's own list, such as a board, never fits another account.
 * One that none can make is only named, once for all of them.
 */
function isAccountsOwn(setting: SettingDefinition): boolean {
	return Boolean(setting.options_source) && !setting.unavailable_reason;
}

function sameFor(setting: SettingDefinition, form: AccountForm, other: AccountForm): boolean {
	const theirs = other.settings.find(({ key }) => key === setting.key);
	if (!theirs || JSON.stringify(theirs) !== JSON.stringify(setting)) return false;
	if (setting.scope !== 'media_item')
		return (
			JSON.stringify(form.values[setting.key] ?? '') ===
			JSON.stringify(other.values[setting.key] ?? '')
		);
	const perFile = ({ files }: AccountForm) =>
		JSON.stringify(files.map(({ source, values }) => [source, values[setting.key] ?? '']));
	return perFile(form) === perFile(other);
}

/** The settings a row shows once, and what is left for each of its accounts. */
export interface DividedSettings {
	shared: SettingDefinition[];
	own: SettingDefinition[][];
}

export function divideSettings(forms: readonly AccountForm[]): DividedSettings {
	const [first, ...others] = forms;
	if (!first) return { shared: [], own: [] };
	if (!others.length) return { shared: [...first.settings], own: [[]] };
	const apart = new Set<string>();
	for (const form of forms)
		for (const setting of form.settings)
			if (
				isAccountsOwn(setting) ||
				forms.some((other) => other !== form && !sameFor(setting, form, other))
			)
				apart.add(familyOf(setting));
	return {
		shared: first.settings.filter((setting) => !apart.has(familyOf(setting))),
		own: forms.map(({ settings }) => settings.filter((setting) => apart.has(familyOf(setting))))
	};
}

/** What an account takes over from the row it joins. */
export function sharedValues(
	settings: readonly SettingDefinition[],
	values: ComposerSettings | undefined
): ComposerSettings {
	const own = new Set(settings.filter(isAccountsOwn).map(({ key }) => key));
	return Object.fromEntries(Object.entries(values ?? {}).filter(([key]) => !own.has(key)));
}
