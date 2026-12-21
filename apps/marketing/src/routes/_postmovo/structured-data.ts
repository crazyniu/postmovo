import brand from '../../../../../config/public-brand.json';
import type { MarketingRouteEntry } from '@openpost/social-images';
import { structuredDataForMarketingPage } from '../_structured-data';
import { coverSrc } from './art';
import {
	agents,
	channelList,
	docsUrl,
	features,
	news,
	postCategory,
	postTopics,
	posts,
	postsInTopic,
	topicPath,
	topics
} from './site';
import { freeChannels, planMonthly } from './pricing';
import { named } from './i18n/fill';
import { defaultLocale, localePath } from './i18n/locales';
import english, { type Messages } from './i18n/messages/en/index';

const siteUrl = brand.url;
const websiteId = `${siteUrl}/#website`;
const softwareId = `${siteUrl}/#software`;
const organizationId = `${siteUrl}/#organization`;

// The upstream graph describes OpenPost: its name, plans, source repository and operator. PostMovo
// keeps the page, breadcrumb and article nodes, which come from the route, and states its own facts.
const upstreamProductIds = new Set([
	websiteId,
	softwareId,
	organizationId,
	`${siteUrl}/#source`,
	`${siteUrl}/#operator`
]);

// One offer per plan. A paid plan's price is its lowest rate: one channel, billed yearly.
function offers() {
	const base = { '@type': 'Offer', priceCurrency: 'USD', url: `${siteUrl}/pricing` };
	return [
		{
			...base,
			name: `${brand.name} Free`,
			description: `Up to ${freeChannels} connected channels.`,
			price: '0'
		},
		...(['essentials', 'team'] as const).map((id) => {
			const price = String(planMonthly(id, 1, 'yearly'));
			return {
				...base,
				name: `${brand.name} ${id === 'team' ? 'Team' : 'Essentials'}`,
				description: 'Per connected channel per month, billed yearly.',
				price,
				priceSpecification: {
					'@type': 'UnitPriceSpecification',
					price,
					priceCurrency: 'USD',
					unitText: 'MONTH',
					referenceQuantity: { '@type': 'QuantitativeValue', value: 1, unitText: 'channel' }
				}
			};
		})
	];
}

interface Crumb {
	name: string;
	path: string;
}

const postAt = (path: string) => posts.find((post) => `/blog/${post.slug}` === path);
const topicAt = (path: string) => topics.find((topic) => topicPath(topic.slug) === path);

// The category and topic names of a blog post, for its meta tags and article data.
export function articleTopics(path: string) {
	const post = postAt(path);
	if (!post) return undefined;
	return { section: postCategory(post)?.name, tags: postTopics(post).map((topic) => topic.name) };
}

/** The language a page's own nodes are written in: its code and its texts. */
export interface PageLanguage {
	code: string;
	texts: Messages;
}

// The trail from the home page to a nested page; top-level pages need none. Blog, news and
// agent pages exist in English only; channel and feature pages are named in the page's language.
function trail(path: string, texts: Messages): Crumb[] {
	const post = postAt(path);
	if (post) {
		const category = postCategory(post);
		return [
			{ name: 'Blog', path: '/blog' },
			...(category ? [{ name: category.name, path: topicPath(category.slug) }] : []),
			{ name: post.title, path }
		];
	}
	const topic = topicAt(path);
	if (topic)
		return [
			{ name: 'Blog', path: '/blog' },
			{ name: topic.name, path }
		];
	const item = news.find((candidate) => `/news/${candidate.slug}` === path);
	if (item)
		return [
			{ name: 'News', path: '/news' },
			{ name: item.title, path }
		];
	const agent = agents.find((candidate) => `/agents/${candidate.slug}` === path);
	if (agent)
		return [
			{ name: 'AI agents', path: '/agents' },
			{ name: agent.name, path }
		];
	const channel = channelList.find((candidate) => `/channels/${candidate.slug}` === path);
	if (channel)
		return [
			{ name: texts.shell.nav.integrations.channels, path: '/channels' },
			{ name: channel.name, path }
		];
	const feature = features.find((candidate) => `/features/${candidate.slug}` === path);
	if (feature)
		return [{ name: named(texts.shell.nav.features, feature.slug)?.title ?? feature.name, path }];
	return [];
}

function breadcrumb(entry: MarketingRouteEntry, page: PageLanguage) {
	const crumbs = trail(entry.path, page.texts);
	if (crumbs.length === 0) return undefined;
	// Each step links the page in this language where there is one, the English page otherwise.
	const url = (path: string) => {
		const local = localePath(page.code, path);
		return local === '/' ? siteUrl : `${siteUrl}${local}`;
	};
	return {
		'@id': `${entry.canonical}#breadcrumb`,
		'@type': 'BreadcrumbList',
		itemListElement: [{ name: page.texts.pages.home, path: '/' }, ...crumbs].map(
			(crumb, index) => ({
				'@type': 'ListItem',
				position: index + 1,
				name: crumb.name,
				item: url(crumb.path)
			})
		)
	};
}

const postSummary = (post: (typeof posts)[number]) => ({
	'@type': 'BlogPosting',
	headline: post.title,
	url: `${siteUrl}/blog/${post.slug}`,
	datePublished: post.date
});

// The blog home lists its posts as a Blog; a topic page lists its own as an ItemList.
function listing(entry: MarketingRouteEntry) {
	if (entry.path === '/blog') {
		return {
			'@id': `${entry.canonical}#blog`,
			'@type': 'Blog',
			name: `${brand.name} blog`,
			description: entry.description,
			url: entry.canonical,
			inLanguage: 'en',
			publisher: { '@id': organizationId },
			blogPost: posts.map(postSummary)
		};
	}
	const topic = topicAt(entry.path);
	if (!topic) return undefined;
	return {
		'@id': `${entry.canonical}#list`,
		'@type': 'ItemList',
		name: topic.title,
		itemListElement: postsInTopic(topic.slug).map((post, index) => ({
			'@type': 'ListItem',
			position: index + 1,
			url: `${siteUrl}/blog/${post.slug}`,
			name: post.title
		}))
	};
}

// `language` is the page's own language: a translated page passes its localized title,
// description and URL in `entry`, and the nodes about that URL say which language they are in.
// `page` gives that language's code and texts, for the breadcrumb's names and links.
export function structuredDataForPage(
	entry: MarketingRouteEntry,
	language = 'en',
	page: PageLanguage = { code: defaultLocale, texts: english }
) {
	const upstream = structuredDataForMarketingPage(entry);
	const softwareBase = {
		'@id': softwareId,
		'@type': ['SoftwareApplication', 'WebApplication'],
		name: brand.name,
		url: siteUrl,
		applicationCategory: 'BusinessApplication',
		operatingSystem: 'Web',
		description: brand.shortDescription,
		softwareHelp: { '@type': 'WebPage', url: docsUrl },
		featureList: [
			'Scheduling, a posting queue and publish now',
			'Several accounts per network',
			'Text and media adjusted for each account',
			'Drafts, scheduled, published and failed posts in one place',
			'MCP server for AI assistants',
			'REST API'
		],
		publisher: { '@id': organizationId },
		image: brand.logo
	};
	const software =
		entry.path === '/' || entry.path === '/pricing'
			? { ...softwareBase, offers: offers() }
			: softwareBase;
	const crumbs = breadcrumb(entry, page);
	const list = listing(entry);
	const post = postAt(entry.path);
	const topicNames = post ? postTopics(post).map((topic) => topic.name) : [];
	// Upstream calls every page under /blog/ an article; a topic page is a list, not a post.
	const isTopic = Boolean(topicAt(entry.path));
	const pageNodes = upstream['@graph']
		.filter((node) => !upstreamProductIds.has(node['@id']))
		.filter((node) => !(isTopic && node['@id'] === `${entry.canonical}#article`))
		.map((node) => {
			if (node['@id'] === `${entry.canonical}#webpage`) {
				const webpage = { ...node, inLanguage: language };
				return crumbs ? { ...webpage, breadcrumb: { '@id': crumbs['@id'] } } : webpage;
			}
			if (node['@id'] === `${entry.canonical}#article` && post) {
				return {
					...node,
					image: [`${siteUrl}${coverSrc(post.cover)}`, entry.imageUrl],
					articleSection: topicNames[0],
					keywords: topicNames.join(', ')
				};
			}
			return node;
		});
	return {
		'@context': upstream['@context'],
		'@graph': [
			{
				'@id': websiteId,
				'@type': 'WebSite',
				name: brand.name,
				url: siteUrl,
				description: brand.shortDescription,
				inLanguage: 'en',
				publisher: { '@id': organizationId },
				about: { '@id': softwareId }
			},
			software,
			{
				'@id': organizationId,
				'@type': 'Organization',
				name: brand.name,
				url: brand.url,
				description: brand.shortDescription,
				logo: { '@type': 'ImageObject', url: brand.logo, width: 512, height: 512 },
				email: brand.email,
				contactPoint: {
					'@type': 'ContactPoint',
					contactType: 'customer support',
					email: brand.email,
					url: `${siteUrl}/contact`,
					availableLanguage: ['English']
				}
			},
			...pageNodes,
			...(crumbs ? [crumbs] : []),
			...(list ? [list] : [])
		]
	};
}
