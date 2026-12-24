// PostMovo fork: phones get the app, computers and tablets the web. Which phone this is, and which
// addresses have to open in the browser even there.
import { safeSameOriginRedirect } from '#lib/redirects.ts';

export type Phone = 'iphone' | 'android';

/** The phone behind a browser, or null for computers, tablets and "request desktop site". */
export function phoneOf(userAgent: string): Phone | null {
	if (/\biP(?:hone|od)\b/u.test(userAgent)) return 'iphone';
	// Android tablets leave "Mobile" out.
	if (/\bAndroid\b/u.test(userAgent) && /\bMobile\b/u.test(userAgent)) return 'android';
	return null;
}

// Links out of a mail, steps another app or a network sent the person to, and pages for people
// without an account. The phone app cannot finish these, so they are never covered.
const browserPages = [
	'/get-app',
	'/preview',
	'/connect',
	'/invite',
	'/verify-email',
	'/forgot-password',
	'/reset-password',
	'/account-deleted',
	'/accounts',
	'/oauth',
	'/cli'
];
// A payment to finish, an answer from a sign-in, and an invitation that counts only on the web.
const browserSteps = ['_ptxn', 'oidc_error', 'ref'];

type Address = Parameters<typeof safeSameOriginRedirect>[0];

/** Whether an address has to open in the browser, also on a phone. */
export function needsBrowser(address: Address): boolean {
	const { pathname, searchParams, origin } = address;
	if (browserPages.some((page) => pathname === page || pathname.startsWith(`${page}/`)))
		return true;
	if (browserSteps.some((step) => searchParams.has(step))) return true;
	// Signing in on the way to such a page.
	const next = safeSameOriginRedirect(address, '');
	return next !== '' && needsBrowser(new URL(next, origin));
}
