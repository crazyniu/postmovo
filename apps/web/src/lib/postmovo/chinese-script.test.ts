import { describe, expect, it } from 'vitest';
import { traditionalChinese } from './chinese-script';

describe('traditionalChinese', () => {
	it.each([
		[['zh-TW', 'zh', 'en-US', 'en'], 'zh-TW'],
		[['zh-HK', 'zh', 'en'], 'zh-TW'],
		[['zh-Hant-MO'], 'zh-TW'],
		[['nl-NL', 'zh-HK'], 'zh-TW'],
		[['zh-CN', 'zh'], undefined],
		[['zh-Hans-HK'], undefined],
		[['en-US', 'zh-HK'], undefined],
		[[], undefined]
	])('reads %j as %s', (languages, locale) => {
		expect(traditionalChinese(languages)).toBe(locale);
	});
});
