import {
	getLocale,
	getTextDirection,
	isLocale,
	setLocale,
	type Locale
} from '#lib/paraglide/runtime.js';

const LOCALE_CHANGED_EVENT = 'openpost:locale-changed';

export const localeLabels = {
	en: 'English',
	es: 'Español',
	fr: 'Français',
	de: 'Deutsch',
	it: 'Italiano',
	pl: 'Polski',
	sk: 'Slovenčina',
	ru: 'Русский',
	pt: 'Português',
	'pt-BR': 'Português do Brasil',
	tr: 'Türkçe',
	ja: '日本語',
	ko: '한국어',
	zh: '简体中文',
	'zh-TW': '繁體中文',
	ar: 'العربية'
} satisfies Record<Locale, string>;

export function getCurrentLocale(): Locale {
	return getLocale();
}

/**
 * The parts of one line with a dot between them; empty ones are left out. Parts that run from
 * right to left are isolated: otherwise the number of "Facebook · 25 ديسمبر" is read with the
 * network and the date falls apart.
 */
export function dotted(parts: readonly (string | number | false | null | undefined)[]): string {
	return joined(parts.filter((part) => part || part === 0).map(String), ' · ');
}

/** Names one after the other, with the comma of the reader's language. */
export function commaList(names: readonly string[]): string {
	return joined(names, comma(getCurrentLocale()));
}

/**
 * A `<bdi>` or an isolate around the text takes its direction from the first letter outside the
 * isolated parts. There is none, so a mark at the start says it: from right to left.
 */
function joined(parts: readonly string[], separator: string): string {
	const text = parts.map(isolated).join(separator);
	return text && getTextDirection() === 'rtl' ? `\u200f${text}` : text;
}

function comma(locale: Locale): string {
	switch (locale) {
		case 'ar':
			return '، ';
		case 'ja':
		case 'zh':
		case 'zh-TW':
			return '、';
		default:
			return ', ';
	}
}

const rightToLeft = /[\p{Script=Arabic}\p{Script=Hebrew}]/u;

/**
 * A handle, a size or a date that keeps its own order inside right-to-left text, or an Arabic or
 * Hebrew name inside a line that runs from left to right.
 */
export function isolated(text: string): string {
	return getTextDirection() === 'rtl' || rightToLeft.test(text) ? `\u2068${text}\u2069` : text;
}

/** "+12" and "−12". In right-to-left text the sign would slip behind its number without the mark. */
export function withSign(value: number, size: string): string {
	const sign = value > 0 ? '+' : value < 0 ? '−' : '';
	return sign && getTextDirection() === 'rtl' ? `\u200e${sign}${size}` : `${sign}${size}`;
}

/** "+3" for what is there but not shown. */
export function andMore(count: number): string {
	return isolated(`+${count}`);
}

/** "3 days". */
export function dayCount(count: number): string {
	return new Intl.NumberFormat(getLocaleTag(), {
		style: 'unit',
		unit: 'day',
		unitDisplay: 'long'
	}).format(count);
}

export function getLocaleTag(locale: Locale = getCurrentLocale()): string {
	switch (locale) {
		case 'es':
			return 'es-ES';
		case 'fr':
			return 'fr-FR';
		case 'de':
			return 'de-DE';
		case 'ru':
			return 'ru-RU';
		case 'it':
			return 'it-IT';
		case 'pl':
			return 'pl-PL';
		case 'sk':
			return 'sk-SK';
		case 'pt':
			return 'pt-PT';
		case 'pt-BR':
			return 'pt-BR';
		case 'tr':
			return 'tr-TR';
		case 'ja':
			return 'ja-JP';
		case 'ko':
			return 'ko-KR';
		case 'zh':
			return 'zh-CN';
		case 'zh-TW':
			return 'zh-TW';
		case 'ar':
			return 'ar-u-nu-latn';
		case 'en':
		default:
			return 'en-US';
	}
}

/** A 0..1 ratio as a whole percentage, with the sign and spacing the current locale uses. */
export function formatPercent(ratio: number, locale: Locale = getCurrentLocale()): string {
	return new Intl.NumberFormat(getLocaleTag(locale), {
		style: 'percent',
		maximumFractionDigits: 0
	}).format(ratio);
}

export function getLocaleRegion(locale: Locale = getCurrentLocale()): string {
	return new Intl.Locale(getLocaleTag(locale)).region ?? 'US';
}

function announceLocaleChange(locale: Locale) {
	if (typeof window === 'undefined') return;
	window.dispatchEvent(new CustomEvent<Locale>(LOCALE_CHANGED_EVENT, { detail: locale }));
}

export function applyDocumentLocale(locale: Locale) {
	if (typeof document === 'undefined') return;
	// Browsers choose fonts by this tag, and "zh" alone does not say Simplified.
	document.documentElement.lang = locale === 'zh' ? getLocaleTag(locale) : locale;
	document.documentElement.dir = getTextDirection(locale);
}

export function switchLocale(locale: Locale, options?: { reload?: boolean }) {
	applyDocumentLocale(locale);
	const result = setLocale(locale, options);
	if (result instanceof Promise) {
		return result.then(() => announceLocaleChange(locale));
	}
	announceLocaleChange(locale);
}

export function onLocaleChange(listener: (locale: Locale) => void): () => void {
	if (typeof window === 'undefined') return () => undefined;
	const handleLocaleChange = (event: Event) => {
		if (event instanceof CustomEvent && isLocale(event.detail)) listener(event.detail);
	};
	window.addEventListener(LOCALE_CHANGED_EVENT, handleLocaleChange);
	return () => window.removeEventListener(LOCALE_CHANGED_EVENT, handleLocaleChange);
}
