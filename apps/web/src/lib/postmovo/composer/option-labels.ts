// PostMovo fork: words for the raw values networks use in a post's
// settings, so a select or a details row never reads "DIRECT_POST".
import { z } from 'zod';
import { commaList } from '#lib/i18n.ts';
import { m } from '#lib/paraglide/messages.js';
import { catalogWords } from './catalog-words.svelte.ts';

const known = new Map<string, () => string>([
	['content_posting_method:DIRECT_POST', m.postmovo_option_post_directly],
	['content_posting_method:UPLOAD', m.postmovo_option_send_to_inbox],
	['privacy_level:PUBLIC_TO_EVERYONE', m.compose_audience_everyone],
	['privacy_level:MUTUAL_FOLLOW_FRIENDS', m.compose_audience_friends],
	['privacy_level:FOLLOWER_OF_CREATOR', m.analytics_summary_followers],
	['privacy_level:SELF_ONLY', m.compose_audience_self],
	['privacy:public', m.preview_public],
	['privacy:unlisted', m.postmovo_privacy_unlisted],
	['privacy:private', m.postmovo_privacy_private],
	['license:youtube', m.compose_setting_license_youtube],
	['license:creativeCommon', m.compose_setting_license_creative_commons]
]);

const details = new Map<string, () => string>([
	['privacy:public', m.postmovo_privacy_public_about],
	['privacy:unlisted', m.postmovo_privacy_unlisted_about],
	['privacy:private', m.postmovo_privacy_private_about]
]);

/** A few words about a choice, for beside its name. */
export function choiceDetail(key: string, option: string): string | undefined {
	return details.get(`${key}:${option}`)?.();
}

// "DIRECT_POST" and "content_posting_method" as plain words.
export function plainWords(token: string): string {
	const words = token.replaceAll(/[_-]+/g, ' ').trim();
	return words.charAt(0).toUpperCase() + words.slice(1).toLowerCase();
}

// The label for one option of a setting. Only a constant such as
// "SELF_ONLY" is reworded; text a person or a network wrote stays as it is.
export function optionLabel(key: string, option: string): string {
	const label = known.get(`${key}:${option}`)?.();
	if (label) return label;
	return /^[A-Z][A-Z0-9_]*$/.test(option) ? catalogWords(plainWords(option)) : option;
}

// The label for one of a setting's own choices, which are always tokens.
export function choiceLabel(key: string, option: string): string {
	return (
		known.get(`${key}:${option}`)?.() ??
		catalogWords(plainWords(option.replaceAll(/([a-z])([A-Z])/g, '$1 $2')))
	);
}

// Parses a stored setting's value into words. Empty text parses to '';
// nested provider data does not parse, so it is left out.
export function settingText(key: string) {
	return z.union([
		z.boolean().transform((flag) => (flag ? m.common_yes() : m.common_no())),
		z.number().transform(String),
		z.string().transform((text) => (text.trim() ? optionLabel(key, text.trim()) : '')),
		z.array(z.string()).transform((list) => commaList(list.map((item) => optionLabel(key, item))))
	]);
}
