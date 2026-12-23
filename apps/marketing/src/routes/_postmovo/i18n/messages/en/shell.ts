// Texts every page shares: the header, the language menu, the footer and the closing band.
// `{price}` (a price with its currency sign), `{free}` and `{year}` are filled in by the page:
// keep them as they are in every language. Product, channel and agent names (PostMovo, YouTube,
// Claude, ChatGPT, Cursor, MCP, API, CLI, n8n, SDK) stay in English.
const shell = {
	skipToContent: 'Skip to content',
	// The button says the current language by its own name; this names the control for screen readers.
	language: 'Language',
	nav: {
		home: 'PostMovo home',
		primary: 'Primary navigation',
		openMenu: 'Open menu',
		closeMenu: 'Close menu',
		login: 'Log in',
		signup: 'Start for {price}',
		pricing: 'Pricing',
		menus: {
			features: 'Features',
			integrations: 'Integrations',
			resources: 'Resources'
		},
		features: {
			publish: {
				title: 'Publish',
				text: 'Plan and schedule posts on a drag-and-drop calendar'
			},
			create: {
				title: 'Create',
				text: 'Collect ideas on a board and turn them into posts'
			},
			community: {
				title: 'Community',
				text: 'Answer comments from your channels in one inbox'
			},
			insights: {
				title: 'Insights',
				text: 'See which posts and channels work best'
			},
			collaborate: {
				title: 'Collaborate',
				text: 'Invite your team and approve posts before they go out'
			},
			agents: {
				title: 'AI agents',
				text: 'Let Claude, ChatGPT or Cursor schedule for you'
			},
			mcp: {
				title: 'MCP server',
				text: 'One URL connects any MCP client'
			}
		},
		allFeatures: 'See all features',
		integrations: {
			channels: 'Channels',
			allChannels: 'See all channels',
			agents: 'AI agents',
			allAgents: 'See all AI agents',
			developers: 'Developers'
		},
		resources: {
			blog: {
				title: 'Blog',
				text: 'Guides on scheduling, AI agents and growth'
			},
			news: {
				title: 'News',
				text: 'New channels and features as they ship'
			},
			docs: {
				title: 'Developer docs',
				text: 'Connect PostMovo to your agents, scripts and apps'
			},
			mcpSetup: {
				title: 'MCP setup',
				text: 'Step-by-step guides for each AI client'
			},
			support: {
				title: 'Support',
				text: 'Account, billing and channel requests'
			}
		}
	},
	footer: {
		ready: {
			title: 'Ready to get started?',
			// Each entry is one line.
			lines: [
				'Grow your social media presence with PostMovo.',
				'Schedule, analyze, and engage with your audience.'
			]
		},
		tagline: 'Agentic social media scheduler for founders and small teams.',
		columns: {
			features: 'Features',
			channels: 'Channels',
			agents: 'AI agents',
			resources: 'Resources',
			company: 'Company'
		},
		links: {
			blog: 'Blog',
			news: 'News',
			docs: 'Docs',
			n8n: 'n8n node',
			sdk: 'TypeScript SDK',
			pricing: 'Pricing',
			contact: 'Contact',
			terms: 'Terms of service',
			privacy: 'Privacy policy',
			refunds: 'Refunds',
			dataDeletion: 'Data deletion'
		},
		rights: '© {year} PostMovo. All rights reserved.'
	},
	cta: {
		title: 'Ready to get started?',
		text: 'Connect your channels and schedule your first post in minutes. It is free for up to {free} channels.',
		button: 'Start for {price}'
	}
};

export default shell;
