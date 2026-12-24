// PostMovo fork: what brought a person to their sign-up. The website and the
// app are two sites, so the website hands over what it saw in the link to the
// app; an account then says which search, post or campaign it came from.
//
// It lives in this page only: nothing is written to the browser, and nothing is
// read when the browser asks not to be tracked.
import { browserPrivacySignalEnabled } from '@openpost/telemetry';

/** What the server is told with a new account. Empty parts are left out. */
export interface SignUpOrigin {
	source?: string;
	medium?: string;
	campaign?: string;
	/** Host of the site the person came from. */
	referrer?: string;
	/** Path of the first page they opened on the website. */
	landing_page?: string;
}

interface Address {
	readonly pathname: string;
	readonly searchParams: Pick<URLSearchParams, 'get' | 'has'>;
}

const OWN_SITE = /(?:^|\.)postmovo\.com$/u;

// The names in a link to the app. They are not utm_*, which would make
// Google Analytics count the step to the app as a new campaign visit.
const linkNames = {
	source: 'from_source',
	medium: 'from_medium',
	campaign: 'from_campaign',
	referrer: 'from_site',
	landing_page: 'from_page'
} as const satisfies Record<keyof SignUpOrigin, string>;
const parts = ['source', 'medium', 'campaign', 'referrer', 'landing_page'] as const;

// An ad's click carries the ad network's own mark even without a campaign link.
const adClicks = [
	[['gclid', 'gbraid', 'wbraid'], 'google', 'cpc'],
	[['msclkid'], 'bing', 'cpc'],
	[['ttclid'], 'tiktok', 'paid_social']
] as const;

function siteOf(referrer: string): string {
	try {
		const host = new URL(referrer).hostname;
		return OWN_SITE.test(host) || host === globalThis.location?.hostname ? '' : host;
	} catch {
		return '';
	}
}

function filled(origin: SignUpOrigin): SignUpOrigin {
	return Object.fromEntries(
		parts.flatMap((part) => (origin[part] ? [[part, origin[part].slice(0, 80)]] : []))
	);
}

/** What a page's address and the page before it say about the visit. */
export function originOf(address: Address, referrer: string): SignUpOrigin {
	const query = address.searchParams;
	const click = adClicks.find(([marks]) => marks.some((mark) => query.has(mark)));
	return filled({
		source: query.get('utm_source') || click?.[1],
		medium: query.get('utm_medium') || click?.[2],
		campaign: query.get('utm_campaign') || undefined,
		referrer: siteOf(referrer),
		landing_page: address.pathname
	});
}

/** The origin the website put into a link to the app, if it did. */
function handedOver(address: Address): SignUpOrigin | undefined {
	const origin = filled(
		Object.fromEntries(parts.map((part) => [part, address.searchParams.get(linkNames[part]) ?? '']))
	);
	return Object.keys(origin).length > 0 ? origin : undefined;
}

/** Puts the origin into a link from the website to the app. */
export function handOver(link: string, origin: SignUpOrigin): string {
	const url = new URL(link);
	for (const part of parts) {
		if (origin[part]) url.searchParams.set(linkNames[part], origin[part]);
	}
	return url.href;
}

let arrival: SignUpOrigin | undefined;

/**
 * Keeps how this visit began. Only the first call counts: someone who goes on
 * to another page still came the same way.
 */
export function rememberArrival(address: Address, referrer: string): void {
	if (arrival || browserPrivacySignalEnabled()) return;
	arrival = handedOver(address) ?? originOf(address, referrer);
	// A person someone else brought in counts for that, not for the site their mail is on.
	if (address.searchParams.has('ref')) {
		arrival = { source: 'refer-a-friend', medium: 'referral' };
	} else if (address.searchParams.get('redirect')?.startsWith('/invite?')) {
		arrival = { source: 'invitation', medium: 'referral' };
	}
}

/** How this visit began; undefined when the browser asks not to be tracked. */
export function currentArrival(): SignUpOrigin | undefined {
	return arrival;
}
