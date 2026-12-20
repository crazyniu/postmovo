// PostMovo public site: links, navigation and channel lists shared by its pages.
// Static for now: nothing here reads the app or billing.
import {
	postmovoAgents,
	postmovoChannels,
	postmovoNews,
	postmovoPosts,
	type PostmovoChannel
} from '@openpost/social-images/postmovo-site';

export const appUrl = 'https://app.postmovo.com';
export const loginUrl = `${appUrl}/login`;
export const signupUrl = `${appUrl}/register`;
export const contactEmail = 'contact@postmovo.com';
export const securityEmail = 'security@postmovo.com';
export const sourceUrl = 'https://github.com/crazyniu/postmovo';
export { postmovoMcpUrl as mcpUrl } from '@openpost/social-images/postmovo-site';

// The current developer documentation. It keeps its own look until it is restyled.
export const docsUrl = 'https://postmovo.com/docs';
export const docsLinks = {
	home: docsUrl,
	start: `${docsUrl}/guides/quickstart`,
	accounts: `${docsUrl}/guides/accounts`,
	api: `${docsUrl}/automate/api`,
	cli: `${docsUrl}/automate/cli`,
	n8n: `${docsUrl}/automate/n8n`,
	sdk: `${docsUrl}/automate/sdk`,
	mcp: `${docsUrl}/mcp`,
	skills: `${docsUrl}/mcp/skills`,
	reference: `${docsUrl}/api-reference`
} as const;
export const agentDocsUrl = (docs: string) => `${docsUrl}/mcp/${docs}`;

export const agents = postmovoAgents;
export const channelList = postmovoChannels;
export const news = postmovoNews;
export const posts = postmovoPosts;
export type { PostmovoAgent, PostmovoChannel } from '@openpost/social-images/postmovo-site';

export const channelName = (channel: PostmovoChannel) => channel.short ?? channel.name;
export const channelNameBySlug = (slug: string) => {
	const channel = postmovoChannels.find((item) => item.slug === slug);
	return channel ? channelName(channel) : slug;
};
export const channelColor = (slug: string) =>
	postmovoChannels.find((channel) => channel.slug === slug)?.color ?? '#1B2140';

export const pricePerChannel = 5;
export const trialDays = 7;
export const trialChannels = 2;

export const formatDate = (iso: string) =>
	new Date(`${iso}T12:00:00Z`).toLocaleDateString('en-US', {
		month: 'long',
		day: 'numeric',
		year: 'numeric',
		timeZone: 'UTC'
	});

// Pages the PostMovo site lists. Upstream's other marketing pages stay in the code, unlinked,
// out of the sitemap and marked noindex until we decide to use them.
export const publicPaths: ReadonlySet<string> = new Set([
	'/',
	'/pricing',
	'/contact',
	'/privacy',
	'/terms',
	'/refunds',
	'/agents',
	'/mcp',
	'/channels',
	'/news',
	'/blog',
	...postmovoAgents.map((agent) => `/agents/${agent.slug}`),
	...postmovoChannels.map((channel) => `/channels/${channel.slug}`),
	...postmovoNews.map((item) => `/news/${item.slug}`),
	...postmovoPosts.map((post) => `/blog/${post.slug}`)
]);
