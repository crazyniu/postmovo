// What the feature and channel pages say in the browser tab and in search results, and the words
// for what each channel publishes. These ride with every page because the document head needs
// them; the pages' own texts are in `features.ts` and `channels.ts`.
//
// Words in braces are filled in by the page: `{count}` (how many networks), `{name}` (a channel's
// name), `{trial}` (how many days are free), `{formats}` (what it publishes, as written under `formats.*.title`) and `{formatsText}`
// (the same, as written under `formats.*.text`). Keep them as they are in every language.
// Channel and product names (YouTube, X, PostMovo) stay as they are.
//
// Search results cut a title off past 60 characters and a description past 160; a Chinese,
// Japanese or Korean character counts as two. A filled-in title longer than that is shown without
// its " - PostMovo" ending (`pageMeta` in `../../head.ts`), so keep that ending exactly as written
// and keep the words before it short.
const pages = {
	// The first step of a breadcrumb trail.
	home: 'Home',
	features: {
		publish: {
			title: 'Social media calendar and post scheduler - PostMovo',
			description:
				'Plan a week of posts on a drag-and-drop calendar, give each channel its own queue and posting times, and publish to every network from one place.'
		},
		create: {
			title: 'Content ideas board for social media - PostMovo',
			description:
				'Save post ideas on a board, tag them, reuse templates and turn the best ideas into a version for each channel when you are ready.'
		},
		community: {
			title: 'Unified social media inbox for comments - PostMovo',
			description:
				'Read and answer comments from your channels in one inbox, with saved replies for the questions you get every week, so no question waits for days.'
		},
		insights: {
			title: 'Social media analytics tool and reports - PostMovo',
			description:
				'See views, engagement, followers and watch time for your channels, sort posts to find what worked, and export a PDF or Markdown report.'
		},
		collaborate: {
			title: 'Social media approval tool for teams - PostMovo',
			description:
				'Set up an approval workflow for social media posts: invite your team, choose who writes and who approves, and review every post before it goes out.'
		}
	},
	// The page that lists every feature.
	featuresIndex: {
		title: 'Social media management tool for small teams - PostMovo',
		description:
			'Everything PostMovo does: a content calendar, an ideas board, one comment inbox, analytics and reports, approvals, AI agents and an API.'
	},
	// The page that lists every channel.
	channels: {
		title: 'Post to all social media at once: {count} networks - PostMovo',
		description:
			'Write one post, adjust it for each network and schedule it everywhere at once: YouTube, TikTok, Bluesky, Mastodon, Discord, Telegram and more.'
	},
	// The page about the MCP server.
	mcp: {
		title: 'Social media MCP server for AI agents - PostMovo',
		description:
			"PostMovo's MCP server lets Claude, ChatGPT, Cursor, Codex and any MCP client schedule and publish posts. Paste one URL and sign in; no API key to copy."
	},
	// One channel's page. A channel with Insights uses `descriptionWithInsights`.
	channel: {
		title: '{name} scheduler: {formats} - PostMovo',
		// Takes the place of `title` when a channel's name and formats make that too long.
		titleShort: '{name} scheduler, free for {trial} days - PostMovo',
		description:
			'Schedule {name} {formatsText} from one calendar and let your AI agent draft them for you. The first {trial} days are free.',
		descriptionWithInsights:
			'Schedule {name} {formatsText} from one calendar, let your AI agent draft them and see what worked in Analytics. Free for {trial} days.'
	},
	// What each channel publishes. `title` stands alone as a label or ends a heading; `text` sits
	// inside a sentence ("Schedule YouTube videos & shorts in bulk"). Use the words each network
	// uses for its own formats in your language.
	formats: {
		facebook: { title: 'Posts, Reels & Stories', text: 'posts, reels & stories' },
		instagram: {
			title: 'Posts, Reels, Carousels & Stories',
			text: 'posts, reels, carousels & stories'
		},
		threads: { title: 'Posts, Threads & Carousels', text: 'posts, threads & carousels' },
		linkedin: { title: 'Posts, Documents & Polls', text: 'posts, documents & polls' },
		bluesky: { title: 'Posts, Threads & Videos', text: 'posts, threads & videos' },
		x: { title: 'Posts, Threads & Polls', text: 'posts, threads & polls' },
		tiktok: { title: 'Videos & Photo Carousels', text: 'videos & photo carousels' },
		youtube: { title: 'Videos & Shorts', text: 'videos & shorts' },
		googlebusiness: { title: 'Updates, Offers & Events', text: 'updates, offers & events' },
		pinterest: { title: 'Pins & Video Pins', text: 'pins & video pins' },
		mastodon: { title: 'Posts & Threads', text: 'posts & threads' },
		discord: { title: 'Channel Announcements', text: 'channel announcements' },
		telegram: { title: 'Channel Posts', text: 'channel posts' },
		slack: { title: 'Channel Messages', text: 'channel messages' },
		tumblr: { title: 'Text, Photo & Video Posts', text: 'text, photo & video posts' },
		wordpress: { title: 'Blog Posts', text: 'blog posts' },
		devto: { title: 'Articles', text: 'articles' },
		nostr: { title: 'Notes & Photos', text: 'notes & photos' },
		twitch: { title: 'Chat Messages', text: 'chat messages' },
		kick: { title: 'Chat Messages', text: 'chat messages' },
		dribbble: { title: 'Shots', text: 'shots' },
		whop: { title: 'Forum Posts', text: 'forum posts' },
		listmonk: { title: 'Email Newsletters', text: 'email newsletters' },
		pixelfed: { title: 'Photos & Albums', text: 'photos & albums' },
		peertube: { title: 'Videos', text: 'videos' },
		lemmy: { title: 'Discussions, Links & Images', text: 'discussions, links & images' },
		piefed: { title: 'Discussions, Links & Images', text: 'discussions, links & images' }
	}
};

export default pages;
