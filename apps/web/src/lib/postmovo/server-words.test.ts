import { describe, expect, it } from 'vitest';
import { loadServerWords, readWords, serverWords, translate } from './server-words.ts';

const words = readWords({
	Privacy: '公开范围',
	photo: '照片',
	'Text is over the %d character limit': '文字超过 $1 个字符的上限',
	'Image is %.2f MB; the maximum is %.2f MB.': '图片为 $1 MB，上限为 $2 MB。',
	'Your %s will be labeled as "Paid partnership".': '你的$1会标注为“付费合作”。'
});

describe('the words of the server', () => {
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

	it('joins what happened and what follows, unless one of them is unknown', async () => {
		await loadServerWords('zh');
		expect(serverWords('Pixelfed is not available right now. PostMovo will try again.')).toBe(
			'Pixelfed 暂时无法访问。PostMovo 会自动重试。'
		);
		expect(
			serverWords(
				'Pixelfed could not be reached. Several tries failed, so publish the post again later.'
			)
		).toBe('暂时连不上 Pixelfed。多次重试仍未成功，请稍后重新发布。');
		const half = 'Pixelfed is not available right now. The moon is full.';
		expect(serverWords(half)).toBe(half);
	});

	it('leaves out the English list behind a refused post', async () => {
		await loadServerWords('zh');
		expect(
			serverWords(
				'This post has errors that block publishing. Fix the issues listed on the post, then try again. mastodon: Text is over the limit.'
			)
		).toBe(
			serverWords(
				'This post has errors that block publishing. Fix the issues listed on the post, then try again.'
			)
		);
		expect(
			serverWords(
				'This post has errors that block publishing. Fix the issues listed on the post, then try again.'
			)
		).toMatch(/\p{Script=Han}/u);
	});

	it('gives the reason a post failed in the reader’s language', async () => {
		await loadServerWords('zh');
		expect(serverWords('TikTok signed this channel out. Reconnect it, then publish again.')).toBe(
			'TikTok 的登录已失效。请重新连接该渠道，然后重新发布。'
		);
		expect(
			serverWords('Your plan keeps 3 API keys. Revoke one or upgrade to create another.')
		).toBe('API 密钥在当前套餐中最多保留 3 个。请撤销一个，或升级套餐后再创建。');
		expect(serverWords('A sentence nobody translated')).toBe('A sentence nobody translated');
	});
});
