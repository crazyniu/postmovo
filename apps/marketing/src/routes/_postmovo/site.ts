// PostMovo public site: links and channel lists shared by its pages.
// Static for now: nothing here reads the app or billing.
export const appUrl = 'https://app.postmovo.com';
export const loginUrl = `${appUrl}/login`;
export const signupUrl = `${appUrl}/register`;
export const contactEmail = 'contact@postmovo.com';
export const securityEmail = 'security@postmovo.com';
export const sourceUrl = 'https://github.com/crazyniu/postmovo';

export const docsLinks = {
	start: 'https://postmovo.com/docs/guides/quickstart',
	accounts: 'https://postmovo.com/docs/guides/accounts',
	api: 'https://postmovo.com/docs/automate/api',
	mcp: 'https://postmovo.com/docs/mcp',
	reference: 'https://postmovo.com/docs/api-reference'
} as const;

export interface Channel {
	slug: string;
	name: string;
	color: string;
	available: boolean;
	note?: string;
}

// Availability is what customers can connect today; a network opens when it approves our app.
export const channels: readonly Channel[] = [
	{ slug: 'youtube', name: 'YouTube', color: '#FF0000', available: true },
	{ slug: 'tiktok', name: 'TikTok', color: '#111111', available: false },
	{ slug: 'instagram', name: 'Instagram', color: '#E1306C', available: false },
	{ slug: 'facebook', name: 'Facebook', color: '#1877F2', available: false },
	{ slug: 'linkedin', name: 'LinkedIn', color: '#0A66C2', available: false },
	{ slug: 'threads', name: 'Threads', color: '#111111', available: false },
	{ slug: 'bluesky', name: 'Bluesky', color: '#1185FE', available: false },
	{ slug: 'pinterest', name: 'Pinterest', color: '#E60023', available: false },
	{ slug: 'x', name: 'X', color: '#111111', available: false, note: 'paid plans' }
];

export const channelColor = (slug: string) =>
	channels.find((channel) => channel.slug === slug)?.color ?? '#111111';

export const pricePerChannel = 5;
export const trialDays = 7;
export const trialChannels = 2;

// Pages the PostMovo site lists. Upstream's other marketing pages stay in the code, unlinked,
// out of the sitemap and marked noindex until we decide to use them.
export const publicPaths: ReadonlySet<string> = new Set([
	'/',
	'/pricing',
	'/contact',
	'/privacy',
	'/terms',
	'/refunds'
]);
