// PostMovo fork: Refer a Friend, as Buffer's page without a reward. A person
// shares a sign-up link with their code. The code a visitor arrived with is
// kept in this browser until they have an account, then claimed once, so the
// sign-up form and its request stay upstream's.
import type { ReadonlyURL } from '$app/state';
import { client } from '#lib/api/client.ts';

const storageKey = 'postmovo.referral';
const codePattern = /^[a-z0-9]{4,32}$/;

/** The sign-up link a person shares. */
export function referralLink(origin: string, code: string): string {
	return `${origin}/register?ref=${encodeURIComponent(code)}`;
}

/** Keeps the code a visitor arrived with until they have an account. */
export function captureReferral(url: ReadonlyURL): void {
	const code = (url.searchParams.get('ref') ?? '').trim().toLowerCase();
	if (!codePattern.test(code)) return;
	try {
		globalThis.localStorage?.setItem(storageKey, code);
	} catch {
		// Private browsing can refuse storage; the referral is then not counted.
	}
}

function pendingReferral(): string {
	try {
		return globalThis.localStorage?.getItem(storageKey) ?? '';
	} catch {
		return '';
	}
}

/**
 * Counts the signed-in person for the link they signed up through. Any answer
 * settles it (counted, not a new account, not a real link); only a failed
 * request leaves the code for the next visit.
 */
export async function claimPendingReferral(): Promise<void> {
	const code = pendingReferral();
	if (!code) return;
	const { response } = await client.POST('/referrals/claim', { body: { code } });
	if (response.status >= 500) return;
	try {
		globalThis.localStorage?.removeItem(storageKey);
	} catch {
		// Nothing to clear when storage is refused.
	}
}
