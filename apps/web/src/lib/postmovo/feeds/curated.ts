// PostMovo fork: Buffer's curated feeds. Public feeds a founder or creator
// might post about, by topic. Addresses checked to serve RSS or Atom on
// 2026-12-20; a feed that moves fails in the add flow like a typed address.
export type CuratedTopic = 'startups' | 'marketing' | 'creators' | 'tech' | 'design' | 'games';

export type CuratedFeed = { name: string; url: string };

export const curatedFeeds: ReadonlyMap<CuratedTopic, readonly CuratedFeed[]> = new Map([
	[
		'startups',
		[
			{ name: 'Hacker News', url: 'https://news.ycombinator.com/rss' },
			{ name: 'Product Hunt', url: 'https://www.producthunt.com/feed' },
			{ name: 'Y Combinator Blog', url: 'https://www.ycombinator.com/blog/rss/' },
			{ name: 'TechCrunch Startups', url: 'https://techcrunch.com/category/startups/feed/' },
			{ name: 'Lenny’s Newsletter', url: 'https://www.lennysnewsletter.com/feed' }
		]
	],
	[
		'marketing',
		[
			{ name: 'HubSpot Marketing Blog', url: 'https://blog.hubspot.com/marketing/rss.xml' },
			{ name: 'Social Media Today', url: 'https://www.socialmediatoday.com/feeds/news/' },
			{ name: 'Marketing Dive', url: 'https://www.marketingdive.com/feeds/news/' },
			{ name: 'Seth’s Blog', url: 'https://seths.blog/feed/' }
		]
	],
	[
		'creators',
		[
			{ name: 'Tubefilter', url: 'https://www.tubefilter.com/feed/' },
			{ name: 'YouTube Official Blog', url: 'https://blog.youtube/rss/' }
		]
	],
	[
		'tech',
		[
			{ name: 'The Verge', url: 'https://www.theverge.com/rss/index.xml' },
			{ name: 'Wired', url: 'https://www.wired.com/feed/rss' },
			{ name: 'Ars Technica', url: 'https://feeds.arstechnica.com/arstechnica/index' },
			{ name: 'MIT Technology Review', url: 'https://www.technologyreview.com/feed/' },
			{ name: 'Stratechery', url: 'https://stratechery.com/feed/' }
		]
	],
	[
		'design',
		[
			{ name: 'Smashing Magazine', url: 'https://www.smashingmagazine.com/feed/' },
			{ name: 'UX Collective', url: 'https://uxdesign.cc/feed' },
			{ name: 'Nielsen Norman Group', url: 'https://www.nngroup.com/feed/rss/' },
			{ name: 'Sidebar', url: 'https://sidebar.io/feed.xml' }
		]
	],
	[
		'games',
		[
			{ name: 'Game Developer', url: 'https://www.gamedeveloper.com/rss.xml' },
			{ name: 'PocketGamer.biz', url: 'https://www.pocketgamer.biz/rss/' }
		]
	]
]);

// Feeds are matched on host and path, so a followed address with another
// scheme, `www.` or trailing slash still counts as followed.
export function feedKey(url: string): string {
	try {
		const parsed = new URL(url);
		return `${parsed.host.replace(/^www\./, '')}${parsed.pathname.replace(/\/+$/, '')}`.toLowerCase();
	} catch {
		return url.trim().toLowerCase();
	}
}
