import brand from '../../../../../config/public-brand.json';
import { splitMarketingListPage, type MarketingRouteEntry } from '@openpost/social-images';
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
import { film, filmShown } from './film';
import { listPage } from './pages';
import { freeChannels, planMonthly } from './pricing';
import { fill, named } from './i18n/fill';
import { defaultLocale, localePath } from './i18n/locales';
import english, { type Messages } from './i18n/messages/en/index';

const siteUrl = brand.url;
const websiteId = `${siteUrl}/#website`;
const softwareId = `${siteUrl}/#software`;
const organizationId = `${siteUrl}/#organization`;

// One offer per plan. A paid plan's price is what one channel costs, billed monthly.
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
			const price = String(planMonthly(id, 1, 'monthly'));
			return {
				...base,
				name: `${brand.name} ${id === 'team' ? 'Team' : 'Essentials'}`,
				description:
					'Per connected channel per month, billed monthly. Yearly billing saves two months.',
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
const newsAt = (path: string) => news.find((item) => `/news/${item.slug}` === path);
const topicAt = (path: string) => topics.find((topic) => topicPath(topic.slug) === path);

// The catalogue records days. A date with a time and an offset is what search engines ask for;
// midnight UTC is the instant the feeds give the same day (`$lib/post-feed.ts`).
const dateTime = (day: string) => `${day}T00:00:00+00:00`;

/** When a blog post or news update was published and when its text last changed. */
export function articleDates(path: string) {
	const item = postAt(path) ?? newsAt(path);
	if (!item) return undefined;
	return { published: dateTime(item.date), modified: dateTime(item.updated ?? item.date) };
}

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
	const list = splitMarketingListPage(path);
	if (list.page > 1) {
		const above =
			list.path === '/blog' ? [{ name: 'Blog', path: '/blog' }] : trail(list.path, texts);
		return [...above, { name: `Page ${list.page}`, path }];
	}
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
	const item = newsAt(path);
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
		return [
			{ name: texts.shell.nav.menus.features, path: '/features' },
			{ name: named(texts.shell.nav.features, feature.slug)?.title ?? feature.name, path }
		];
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
	datePublished: dateTime(post.date)
});

interface ListedPage {
	name: string;
	path: string;
}

// An index page names the pages it lists, in the order it shows them.
// A later page of a long list goes on counting where the page before it stopped.
function itemList(
	entry: MarketingRouteEntry,
	name: string,
	pages: readonly ListedPage[],
	start = 0
) {
	return {
		'@id': `${entry.canonical}#list`,
		'@type': 'ItemList',
		name,
		numberOfItems: pages.length,
		itemListElement: pages.map((page, index) => ({
			'@type': 'ListItem',
			position: start + index + 1,
			url: `${siteUrl}${page.path}`,
			name: page.name
		}))
	};
}

// The blog lists the posts on the page as a Blog. The feature, channel, agent, news and topic indexes list
// their pages as an ItemList; the feature and channel indexes link their pages in their own language.
function listing(entry: MarketingRouteEntry, page: PageLanguage) {
	const list = splitMarketingListPage(entry.path);
	if (list.path === '/blog') {
		return {
			'@id': `${siteUrl}/blog#blog`,
			'@type': 'Blog',
			name: `${brand.name} blog`,
			description: entry.description,
			url: `${siteUrl}/blog`,
			inLanguage: 'en',
			publisher: { '@id': organizationId },
			blogPost: listPage('/blog', posts, list.page).items.map(postSummary)
		};
	}
	if (entry.path === '/features') {
		return itemList(
			entry,
			page.texts.shell.nav.menus.features,
			features.map((feature) => ({
				name: named(page.texts.shell.nav.features, feature.slug)?.title ?? feature.name,
				path: localePath(page.code, `/features/${feature.slug}`)
			}))
		);
	}
	if (entry.path === '/channels') {
		return itemList(
			entry,
			page.texts.shell.nav.integrations.channels,
			channelList.map((channel) => ({
				name: channel.name,
				path: localePath(page.code, `/channels/${channel.slug}`)
			}))
		);
	}
	if (entry.path === '/agents') {
		return itemList(
			entry,
			'AI agents',
			agents.map((agent) => ({ name: agent.name, path: `/agents/${agent.slug}` }))
		);
	}
	if (entry.path === '/news') {
		return itemList(
			entry,
			`${brand.name} news`,
			news.map((item) => ({ name: item.title, path: `/news/${item.slug}` }))
		);
	}
	const topic = topicAt(list.path);
	if (!topic) return undefined;
	const { items, start } = listPage(list.path, postsInTopic(topic.slug), list.page);
	return itemList(
		entry,
		topic.title,
		items.map((post) => ({ name: post.title, path: `/blog/${post.slug}` })),
		start
	);
}

// A blog post or a news item; every other page, topic pages included, is not an article.
function articleNode(entry: MarketingRouteEntry) {
	const dates = articleDates(entry.path);
	if (!dates) return undefined;
	const post = postAt(entry.path);
	const topicNames = post ? postTopics(post).map((topic) => topic.name) : [];
	return {
		'@id': `${entry.canonical}#article`,
		'@type': post ? 'BlogPosting' : 'NewsArticle',
		headline: entry.socialTitle,
		description: entry.description,
		url: entry.canonical,
		image: post ? [`${siteUrl}${coverSrc(post.cover)}`, entry.imageUrl] : entry.imageUrl,
		inLanguage: 'en',
		author: { '@id': organizationId },
		publisher: { '@id': organizationId },
		mainEntityOfPage: { '@id': `${entry.canonical}#webpage` },
		about: { '@id': softwareId },
		datePublished: dates.published,
		dateModified: dates.modified,
		articleSection: topicNames[0],
		keywords: post ? topicNames.join(', ') : undefined
	};
}

// The film on the home page, for video search. What it writes in the picture is English.
function filmNode(texts: Messages) {
	return {
		'@id': `${siteUrl}/#film`,
		'@type': 'VideoObject',
		name: fill(texts.home.film.title, { seconds: film.seconds }),
		description: texts.home.film.description,
		thumbnailUrl: `${siteUrl}${film.poster}`,
		contentUrl: `${siteUrl}${film.src}`,
		uploadDate: film.uploaded,
		duration: `PT${film.seconds}S`,
		width: film.width,
		height: film.height,
		inLanguage: 'en',
		about: { '@id': softwareId },
		publisher: { '@id': organizationId }
	};
}

// The home page's canonical URL has no path, so `<url>#name` would differ from the site's own
// nodes (`https://postmovo.com/#website`). Every node of the home page takes that one form.
// The graph is plain JSON, so the ids are rewritten in its written form: every string value that
// starts with the path-less URL and a `#`.
function withSiteIds<T>(graph: T): T {
	return JSON.parse(JSON.stringify(graph).replaceAll(`"${siteUrl}#`, `"${siteUrl}/#`));
}

// `language` is the page's own language: a translated page passes its localized title,
// description and URL in `entry`, and the nodes about that URL say which language they are in.
// `page` gives that language's code and texts, for the breadcrumb's names and links.
export function structuredDataForPage(
	entry: MarketingRouteEntry,
	language = 'en',
	page: PageLanguage = { code: defaultLocale, texts: english }
) {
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
	const list = listing(entry, page);
	const webpage = {
		'@id': `${entry.canonical}#webpage`,
		'@type': entry.path === '/contact' ? 'ContactPage' : 'WebPage',
		url: entry.canonical,
		name: entry.title,
		description: entry.description,
		inLanguage: language,
		isPartOf: { '@id': websiteId },
		about: { '@id': softwareId },
		publisher: { '@id': organizationId },
		primaryImageOfPage: { '@type': 'ImageObject', url: entry.imageUrl },
		// JSON leaves out what is undefined.
		dateModified: entry.lastModified ? dateTime(entry.lastModified) : undefined,
		mainEntity: list ? { '@id': list['@id'] } : undefined,
		video: filmShown && entry.path === '/' ? { '@id': `${siteUrl}/#film` } : undefined,
		breadcrumb: crumbs ? { '@id': crumbs['@id'] } : undefined
	};
	const article = articleNode(entry);
	const data = {
		'@context': 'https://schema.org',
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
			webpage,
			...(filmShown && entry.path === '/' ? [filmNode(page.texts)] : []),
			...(article ? [article] : []),
			...(crumbs ? [crumbs] : []),
			...(list ? [list] : [])
		]
	};
	return entry.canonical === siteUrl ? withSiteIds(data) : data;
}
