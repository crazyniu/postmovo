import { afterEach, describe, expect, it, vi } from 'vitest';
import { captureReferral, referralLink } from './referral.ts';

// A browser's storage, reduced to what the capture writes.
function stubStorage() {
	const stored = new Map<string, string>();
	vi.stubGlobal('localStorage', {
		getItem: (key: string) => stored.get(key) ?? null,
		setItem: (key: string, value: string) => void stored.set(key, value),
		removeItem: (key: string) => void stored.delete(key)
	});
	return stored;
}

afterEach(() => vi.unstubAllGlobals());

describe('referral links', () => {
	it('builds a sign-up link that carries the code', () => {
		expect(referralLink('https://app.example.com', 'abcd2345')).toBe(
			'https://app.example.com/register?ref=abcd2345'
		);
	});

	it('keeps the code of the link a visitor arrived with, in lower case', () => {
		const stored = stubStorage();
		captureReferral(new URL('https://app.example.com/register?ref=ABCD2345'));
		expect([...stored.values()]).toEqual(['abcd2345']);
	});

	it('keeps nothing for a missing code or text that cannot be one', () => {
		const stored = stubStorage();
		captureReferral(new URL('https://app.example.com/register'));
		captureReferral(new URL('https://app.example.com/register?ref=a'));
		captureReferral(new URL('https://app.example.com/register?ref=%3Cscript%3E'));
		expect(stored.size).toBe(0);
	});
});
