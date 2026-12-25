// Home page texts. `{count}`, `{live}` (how many networks are open today), `{trial}`, `{seconds}`, `{channels}`, `{mcpUrl}` and `{pricing}` are filled in by
// the page; keep them as they are in every language.
const home = {
	meta: {
		title: 'Social media scheduler and planner, {trial} days free - PostMovo',
		description:
			'Schedule posts and videos to {count} social networks from one calendar, by hand or through ChatGPT and Claude. Free for the first {trial} days.'
	},
	hero: {
		title: 'Schedule and publish your social media [from one place]',
		sub: 'Write a post once, queue it for {count} networks, answer comments and see what works. Do it yourself, or let ChatGPT or Claude do it for you.',
		cta: 'Get started for free',
		note: 'Free for the first {trial} days',
		channelsLabel: 'Supported channels'
	},
	film: {
		watch: 'Watch the video',
		title: 'PostMovo in {seconds} seconds',
		description:
			'A short film without speech: write a post once, adjust it for each network, reach all of them from one calendar, let an AI assistant plan your videos and answer your comments, do the same from your phone, see what worked, and run it on your own server.'
	},
	core: {
		heading: 'Core features',
		learnMore: 'Learn more',
		publish: {
			label: 'Publish',
			title: 'Plan the week and publish on schedule',
			text: 'See every post on one calendar. Give each channel its own queue and posting times, and PostMovo publishes on time.'
		},
		create: {
			label: 'Create',
			title: 'Keep every idea and turn the best into posts',
			text: 'Save ideas the moment you have them, tag them, and turn them into posts when you are ready.'
		},
		community: {
			label: 'Inbox',
			title: 'Answer comments in one place',
			text: 'Read and answer comments from your channels in one list, with saved replies for the questions you get every week.'
		},
		insights: {
			label: 'Analytics',
			title: 'See what works',
			text: 'See how your channels and posts are doing, find what worked, and export a report when you need one.'
		}
	},
	more: {
		heading: 'And more',
		collaborate: {
			title: 'Collaborate',
			text: 'Bring your team into one workspace with roles, and let posts wait for approval before they go out.'
		},
		agents: {
			title: 'AI assistants',
			text: 'Connect ChatGPT, Claude, Cursor and other assistants. They draft and schedule posts in your workspace.'
		},
		api: {
			title: 'API and automation',
			text: 'A REST API, webhooks, a TypeScript SDK, a CLI and an n8n node for everything you want to automate.'
		}
	},
	channels: {
		title: 'Connect your channels'
	},
	assistant: {
		eyebrow: 'MCP · API · Agents',
		title: 'Plan and post [from your AI assistant]',
		text: 'Connect PostMovo to ChatGPT or Claude and run your posting from a conversation. You allow one workspace or all of them when you connect.',
		askLabel: 'Ask:',
		ask: '“What were my top posts this month?” Your assistant reads the numbers from PostMovo.',
		planLabel: 'Plan:',
		plan: 'Turn what worked into next week’s posts.',
		postLabel: 'Post:',
		post: 'The posts land in your queue, at the times you set.',
		learnMore: 'Learn more',
		docs: 'Read the docs',
		chatPrompt:
			'Schedule this week’s three Shorts to YouTube, TikTok and Instagram, one per day at 6pm.',
		chatReply:
			'Done. I found your three videos, wrote a caption for each network and queued them for Mon, Wed and Fri at 6:00 PM. Please approve the ones for YouTube in PostMovo.',
		chatDone: 'Scheduled in PostMovo',
		// The words of the chat app the sample is drawn in.
		chatApp: {
			using: 'Using PostMovo',
			newChat: 'New chat',
			search: 'Search chats',
			library: 'Library',
			ask: 'Ask anything'
		}
	},
	// YouTube's rules ask for this; the privacy policy says the same. Change them together.
	youtube: {
		title: 'You approve every YouTube upload and reply',
		text: 'PostMovo uses YouTube API Services to publish your videos and to show their comments and numbers. Nothing goes to YouTube until you say so.',
		approve: {
			title: 'You check each video',
			text: 'Signed in to PostMovo, you check the video, its title and its settings, then schedule or publish it yourself. You send every reply to a comment yourself, too.'
		},
		assistants: {
			title: 'AI assistants and apps ask first',
			text: 'What ChatGPT, Claude, the API, the CLI or n8n plan for YouTube waits until you approve it in PostMovo. If the video, text or settings change, you are asked again.'
		},
		data: {
			title: 'You choose who sees your data',
			text: 'An assistant or app sees your YouTube channel, comments and numbers only if you connect it, and only in the workspaces you pick. You can remove it at any time.'
		},
		privacy: 'Read the privacy policy',
		docs: 'How approval works'
	},
	resources: {
		eyebrow: 'Resources',
		title: 'Learn, build and get help',
		text: 'Guides for posting better, documentation for building on PostMovo, and help when you need it.'
	},
	facts: {
		eyebrow: 'No surprises',
		title: 'The numbers, up front',
		text: 'What PostMovo covers and what it costs, before you sign up.',
		button: 'See pricing',
		// Each line stands under a big number: networks, assistants, free days, the monthly price.
		networks: 'social networks to publish to',
		assistants: 'AI assistants and agents you can connect',
		trial: 'free days to try it',
		price: 'a month for {essentialsChannels} channels, or {yearly} a year'
	},
	cta: {
		title: 'Put your social media [on a schedule]',
		note: 'Free for the first {trial} days. Signing up needs no card.'
	},
	faq: {
		title: 'Frequently asked questions',
		items: [
			{
				question: 'What is PostMovo?',
				answer: [
					'PostMovo is a social media scheduler. You write a post once, pick the channels, and it publishes each one on schedule. Comments and results come back to the same place.',
					'You can also let an AI assistant such as ChatGPT or Claude plan, write and schedule posts for you. Everything lands on one calendar.'
				]
			},
			{
				question: 'Which social networks does PostMovo support?',
				answer: [
					'PostMovo publishes to {channels}.',
					'You can connect {live} of them today, among them YouTube, Discord, Bluesky, Mastodon, Tumblr and WordPress. The others open as each network approves our app.'
				]
			},
			{
				question: 'Can I post the same content to several networks at once?',
				answer: [
					'Yes. Write a post once, pick the channels, and PostMovo gives each one its own version, so you can change the caption, media or settings per network before it goes out.'
				]
			},
			{
				question: 'Can AI assistants like ChatGPT or Claude post through PostMovo?',
				answer: [
					'Yes. Add one MCP URL ({mcpUrl}) to your assistant, sign in to PostMovo, and allow one workspace or all of them. The assistant can then list your channels, draft posts, schedule them and report on results.',
					'On YouTube, every video and every reply to a comment waits until you approve it in PostMovo.'
				]
			},
			{
				question: 'Does PostMovo have an API and webhooks?',
				answer: [
					'Yes. Every account includes the REST API for posts, media and channels, webhooks for post and channel events, a TypeScript SDK, a CLI and an n8n node.',
					'A YouTube video or reply sent through the API waits until you approve it in PostMovo.'
				]
			},
			{
				question: 'What analytics does PostMovo show?',
				answer: [
					'Analytics shows views, engagement, followers and more for each post and channel, from each network’s official API. You can export a PDF report or share a summary as a post.'
				]
			},
			{
				question: 'Can I work with a team?',
				answer: [
					'Yes. The Team and Agency plans have unlimited team members, access levels and content approval, so a post can wait for review before it goes out.'
				]
			},
			{
				question: 'How much does PostMovo cost?',
				answer: ['{pricing}']
			}
		]
	}
};

export default home;
