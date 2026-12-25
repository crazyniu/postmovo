import { afterEach, describe, expect, it } from 'vitest';
import { offlineTranslations } from './offline-translations';
import { commaList, dotted, getLocaleRegion, getLocaleTag, localeLabels, withSign } from './i18n';
import { baseLocale, getTextDirection, overwriteGetLocale } from './paraglide/runtime';

afterEach(() => overwriteGetLocale(() => baseLocale));

it('lists names with the comma of the language, and from right to left in Arabic', () => {
	expect(commaList(['Facebook', 'X (Twitter)'])).toBe('Facebook, X (Twitter)');
	overwriteGetLocale(() => 'ja');
	expect(commaList(['Facebook', 'X (Twitter)'])).toBe('Facebook、X (Twitter)');
	overwriteGetLocale(() => 'ar');
	// Each name keeps its own order. Without the mark at the start a list inside another isolate
	// runs from left to right, the last name first.
	expect(commaList(['Facebook', 'X (Twitter)'])).toBe(
		'\u200f\u2068Facebook\u2069، \u2068X (Twitter)\u2069'
	);
	expect(dotted(['Facebook', null, 25])).toBe('\u200f\u2068Facebook\u2069 · \u206825\u2069');
	expect(commaList([])).toBe('');
});

it('keeps Arabic names in their places in a line that runs from left to right', () => {
	expect(commaList(['مقهى', 'مطعم', 'Bakery'])).toBe('\u2068مقهى\u2069, \u2068مطعم\u2069, Bakery');
});

it('keeps a sign before its number in Arabic, as the browser writes one', () => {
	expect([withSign(25, '25%'), withSign(-3, '3'), withSign(0, '0')]).toEqual(['+25%', '−3', '0']);
	overwriteGetLocale(() => 'ar');
	const own = new Intl.NumberFormat(getLocaleTag(), { signDisplay: 'exceptZero' });
	expect(withSign(25, '25')).toBe(own.format(25));
	expect(withSign(0, '0')).toBe(own.format(0));
});

describe('Arabic locale formatting', () => {
	it('formats Arabic with Arabic month names, Western digits, valid region fallback and RTL direction', () => {
		const locale = getLocaleTag('ar');
		expect(localeLabels.ar).toBe('العربية');
		expect(getLocaleRegion('ar')).toBe('US');
		expect(getLocaleRegion('pt-BR')).toBe('BR');
		expect(getTextDirection('ar')).toBe('rtl');
		expect(getTextDirection('en')).toBe('ltr');
		expect(new Intl.NumberFormat(locale).format(12345.6)).toBe('12,345.6');
		expect(
			new Intl.DateTimeFormat(locale, {
				day: 'numeric',
				month: 'long',
				year: 'numeric',
				timeZone: 'UTC'
			}).formatToParts(new Date('2026-10-14T12:00:00Z'))
		).toEqual(
			expect.arrayContaining([
				{ type: 'day', value: '14' },
				{ type: 'month', value: 'أكتوبر' },
				{ type: 'year', value: '2026' }
			])
		);
		expect(offlineTranslations.ar[2]).toBe('إعادة المحاولة');
	});
});

describe('Polish locale formatting', () => {
	it('formats Polish with Polish month names, Polish separators and the Polish region', () => {
		const locale = getLocaleTag('pl');
		expect(localeLabels.pl).toBe('Polski');
		expect(getLocaleRegion('pl')).toBe('PL');
		expect(getTextDirection('pl')).toBe('ltr');
		expect(new Intl.NumberFormat(locale).format(12345.6)).toBe('12\u00a0345,6');
		expect(
			new Intl.DateTimeFormat(locale, {
				day: 'numeric',
				month: 'long',
				timeZone: 'UTC'
			}).format(new Date('2026-10-14T12:00:00Z'))
		).toBe('14 października');
		expect(offlineTranslations.pl[2]).toBe('Spróbuj ponownie');
	});
});

it('offers Slovak and formats publication dates for Slovakia', () => {
	expect(localeLabels.sk).toBe('Slovenčina');
	expect(getLocaleRegion('sk')).toBe('SK');
	expect(
		new Intl.DateTimeFormat(getLocaleTag('sk'), {
			day: 'numeric',
			month: 'long',
			timeZone: 'UTC'
		}).format(new Date('2026-10-14T12:00:00Z'))
	).toBe('14. októbra');
	expect(offlineTranslations.sk[2]).toBe('Skúsiť znova');
});
