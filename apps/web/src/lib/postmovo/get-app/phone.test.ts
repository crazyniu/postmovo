import { describe, expect, it } from 'vitest';
import { needsBrowser, phoneOf } from './phone.ts';

const address = (path: string) => new URL(path, 'https://app.postmovo.com');

describe('phoneOf', () => {
	it.each([
		[
			'iPhone Safari',
			'Mozilla/5.0 (iPhone; CPU iPhone OS 18_5 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.5 Mobile/15E148 Safari/604.1',
			'iphone'
		],
		[
			'a link opened inside Instagram',
			'Mozilla/5.0 (iPhone; CPU iPhone OS 18_5 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Mobile/15E148 Instagram 390.0.0',
			'iphone'
		],
		[
			'Android Chrome',
			'Mozilla/5.0 (Linux; Android 10; K) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/137.0.0.0 Mobile Safari/537.36',
			'android'
		],
		[
			'an Android tablet',
			'Mozilla/5.0 (Linux; Android 10; K) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/137.0.0.0 Safari/537.36',
			null
		],
		[
			'an iPad, or an iPhone that asks for the desktop site',
			'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.5 Safari/605.1.15',
			null
		]
	])('%s', (_name, userAgent, phone) => {
		expect(phoneOf(userAgent)).toBe(phone);
	});
});

describe('needsBrowser', () => {
	it.each([
		'/verify-email?id=1',
		'/reset-password?token=t',
		'/invite?token=t',
		'/connect/abc',
		'/oauth/authorize?client_id=x',
		'/accounts/callback?code=1',
		'/subscribe?_ptxn=txn_1',
		'/register?ref=maya',
		'/login?redirect=%2Finvite%3Ftoken%3Dt',
		'/login?redirect=%2Foauth%2Fauthorize%3Fclient_id%3Dx'
	])('%s opens in the browser', (path) => {
		expect(needsBrowser(address(path))).toBe(true);
	});

	it.each(['/', '/login', '/register', '/calendar', '/login?redirect=%2Fcalendar', '/connections'])(
		'%s leads to the app',
		(path) => {
			expect(needsBrowser(address(path))).toBe(false);
		}
	);
});
