import { defineCustomClientStrategy, isLocale, type Locale } from '#lib/paraglide/runtime.js';

// Browsers in Hong Kong and Macao ask for "zh-HK" or "zh-Hant-HK". Paraglide shortens a tag it does
// not know to "zh", which is Simplified Chinese here, so these readers get the Taiwan texts instead.
const TRADITIONAL = /^zh-(?:hant|tw|hk|mo)\b/iu;

/** Traditional Chinese when that is the first language of the browser that the app speaks. */
export function traditionalChinese(languages: readonly string[]): Locale | undefined {
	const first = languages.find((tag) => isLocale(tag) || isLocale(tag.split('-')[0]));
	return first && TRADITIONAL.test(first) ? 'zh-TW' : undefined;
}

/** Call before the first message is read; `paraglide.config.js` lists the strategy by this name. */
export function recognizeTraditionalChinese() {
	defineCustomClientStrategy('custom-chinese-script', {
		getLocale: () => traditionalChinese(navigator.languages),
		setLocale: () => undefined
	});
}
