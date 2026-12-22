import { describe, expect, it } from 'vitest';
import { readWords, translate } from './catalog-words.svelte.ts';

const words = readWords({
	Privacy: '公开范围',
	photo: '照片',
	'Text is over the %d character limit': '文字超过 $1 个字符的上限',
	'Image is %.2f MB; the maximum is %.2f MB.': '图片为 $1 MB，上限为 $2 MB。',
	'Your %s will be labeled as "Paid partnership".': '你的$1会标注为“付费合作”。'
});

describe('catalogue words', () => {
	it('translates a known text and keeps an unknown one', () => {
		expect(translate('Privacy', words)).toBe('公开范围');
		expect(translate('A new setting', words)).toBe('A new setting');
	});

	it('keeps the values of a text, in order', () => {
		expect(translate('Text is over the 280 character limit', words)).toBe(
			'文字超过 280 个字符的上限'
		);
		expect(translate('Image is 12.50 MB; the maximum is 5.00 MB.', words)).toBe(
			'图片为 12.50 MB，上限为 5.00 MB。'
		);
	});

	it('translates a value that is a word of its own', () => {
		expect(translate('Your photo will be labeled as "Paid partnership".', words)).toBe(
			'你的照片会标注为“付费合作”。'
		);
	});
});
