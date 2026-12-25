// PostMovo public site: links, navigation and channel lists shared by its pages.
// Static for now: nothing here reads the app or billing.
import {
	postmovoAgents,
	postmovoChannels,
	postmovoFeatures,
	postmovoMcpUrl,
	postmovoNews,
	postmovoPosts,
	postmovoTopics,
	type PostmovoChannel,
	type PostmovoPost,
	type PostmovoTopic
} from '@openpost/social-images/postmovo-site';
import { splitMarketingListPage } from '@openpost/social-images';
// Only the language list: this file is also read by build scripts, which have no page state.
import { localizedRoutes } from './i18n/locales';

const appUrl = 'https://app.postmovo.com';
export const loginUrl = `${appUrl}/login`;
export const signupUrl = `${appUrl}/register`;
export const contactEmail = 'contact@postmovo.com';
export const securityEmail = 'security@postmovo.com';
export { postmovoMcpUrl as mcpUrl } from '@openpost/social-images/postmovo-site';
/** What people paste into any agent to connect it; the app copies the same words in 16 languages. */
export const setupPrompt = `Set up the PostMovo MCP server in this app. Name: postmovo. Address: ${postmovoMcpUrl} (Streamable HTTP, OAuth sign-in). Add it the way this app does it, keep my other settings and update an entry that already exists. Then guide me through the sign-in in the browser, check the connection and list the tools. Tell me if I have to restart. If you cannot change the settings yourself, show me where to click. Guides: https://postmovo.com/agents.md`;

// The current developer documentation. It keeps its own look until it is restyled.
export const docsUrl = 'https://postmovo.com/docs';
export const docsLinks = {
	home: docsUrl,
	start: `${docsUrl}/guides/quickstart`,
	api: `${docsUrl}/automate/api`,
	cli: `${docsUrl}/automate/cli`,
	n8n: `${docsUrl}/automate/n8n`,
	sdk: `${docsUrl}/automate/sdk`,
	mcp: `${docsUrl}/mcp`,
	skills: `${docsUrl}/mcp/skills`,
	reference: `${docsUrl}/api-reference`,
	youtube: `${docsUrl}/guides/approvals#youtube-needs-your-approval`,
	mediaLimits: `${docsUrl}/guides/media-limits`
} as const;
export const agentDocsUrl = (docs: string) => `${docsUrl}/mcp/${docs}`;

export const agents = postmovoAgents;
export const channelList = postmovoChannels;
// The channels customers can connect today; the others open as each network approves our app.
export const openChannels = postmovoChannels.filter((channel) => channel.live);
// The networks people look for first. Drawings with room for a few channels show these.
export const featuredChannels = postmovoChannels.slice(0, 13);
export const features = postmovoFeatures;
export const news = postmovoNews;
export const posts = postmovoPosts;
export type {
	PostmovoAgent,
	PostmovoChannel,
	PostmovoFeature,
	PostmovoPost,
	PostmovoTopic
} from '@openpost/social-images/postmovo-site';

export const channelName = (channel: PostmovoChannel) => channel.short ?? channel.name;
export const channelColor = (slug: string) =>
	postmovoChannels.find((channel) => channel.slug === slug)?.color ?? '#1B2140';

export const formatShortDate = (iso: string) =>
	new Date(`${iso}T12:00:00Z`).toLocaleDateString('en-US', {
		month: 'short',
		day: 'numeric',
		year: 'numeric',
		timeZone: 'UTC'
	});

// Blog topics that have at least one post, in catalogue order. Each has a page at `topicPath`.
export const topics: readonly PostmovoTopic[] = postmovoTopics.filter((topic) =>
	postmovoPosts.some((post) => post.topics.includes(topic.slug))
);
export const topicPath = (slug: string) => `/blog/topic/${slug}`;
export const postsInTopic = (slug: string) =>
	postmovoPosts.filter((post) => post.topics.includes(slug));
export const postTopics = (post: PostmovoPost): readonly PostmovoTopic[] =>
	post.topics.flatMap((slug) => topics.filter((topic) => topic.slug === slug));
// A post's category is its first topic.
export const postCategory = (post: PostmovoPost) => postTopics(post)[0];
// A topic page with one post repeats that post's card and adds nothing yet. The topic list and
// the sitemap name a topic once a second post joins it; until then only its post links to it.
export const listedTopics: readonly PostmovoTopic[] = topics.filter(
	(topic) => postsInTopic(topic.slug).length >= 2
);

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
	'/features',
	'/channels',
	'/news',
	'/blog',
	...postmovoAgents.map((agent) => `/agents/${agent.slug}`),
	...postmovoFeatures.map((feature) => `/features/${feature.slug}`),
	...postmovoChannels.map((channel) => `/channels/${channel.slug}`),
	...postmovoNews.map((item) => `/news/${item.slug}`),
	...postmovoPosts.map((post) => `/blog/${post.slug}`),
	...topics.map((topic) => topicPath(topic.slug)),
	// The pages that exist in every language, under each language's prefix.
	...localizedRoutes.map((route) => route.path)
]);

// Search engines get every public page except the topic pages `listedTopics` leaves out. Those
// are served, marked noindex and left out of the sitemap and the agent indexes.
const unlistedTopicPaths = new Set(
	topics.filter((topic) => !listedTopics.includes(topic)).map((topic) => topicPath(topic.slug))
);
export const indexablePaths: ReadonlySet<string> = new Set(
	[...publicPaths].filter((path) => !unlistedTopicPaths.has(path))
);
// The further pages of a list are indexed when its first page is.
export const isIndexable = (path: string) => indexablePaths.has(splitMarketingListPage(path).path);
