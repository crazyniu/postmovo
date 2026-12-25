// Pricing page texts. Words in braces are filled in by the page (`{price}`, `{yearly}`,
// `{essentialsChannels}`, `{trial}`, `{count}`, `{total}`, `{cta}`, `{plan}` and the like): keep them as
// they are in every language. Prices arrive with their currency sign ("$19"), so never type a number
// or a sign next to one. Essentials, Team, Agency and product names stay in English.
const pricing = {
	meta: {
		title: 'PostMovo pricing: from {price} a month for {essentialsChannels} channels',
		description:
			'Essentials is {essentials} a month for {essentialsChannels} channels, Team {team} for {teamChannels} and Agency {agency} for {agencyChannels}. The first {trial} days are free, and yearly billing saves {months} months.'
	},
	// One sentence other pages quote when they mention the price.
	line: 'Plans start at {price} a month, or {yearly} a year, for {essentialsChannels} channels. Every plan is free for the first {trial} days.',
	hero: {
		// The words in square brackets get the hand-drawn underline. Keep one bracketed part.
		title: 'One [flat price] for all your channels',
		text: 'Pick the plan with enough channels. Every network, the queue and AI agents are in all of them, and the first {trial} days are free.'
	},
	controls: {
		plans: 'Plans',
		channels: '{count} channels',
		billing: 'Billing frequency',
		monthly: 'Monthly',
		yearly: 'Yearly',
		save: 'Save {months} months'
	},
	plans: {
		recommended: 'Recommended',
		perMonth: '/month',
		billedYearly: '{total} billed yearly',
		billedMonthly: 'billed monthly',
		// Read by screen readers on each card's button: "Get started on the Team plan".
		ctaLabel: '{cta} on the {plan} plan',
		// Under the cards while plans are not on sale yet, and from the day they are.
		before:
			'Paid plans open soon. Until then a new account is free for {free} channels, and can try Team for {trial} days without a card.',
		note: 'Signing up, connecting channels and writing posts is free and needs no card. You choose a plan when your first post goes out.',
		essentials: {
			name: 'Essentials',
			tagline: 'For one person who publishes to a few channels.',
			listLabel: 'Included:',
			features: [
				'{essentialsChannels} channels',
				'Every network, X included',
				'Unlimited scheduled posts and threads',
				'{essentialsPosts} posts a month on X',
				'Unlimited ideas',
				'Analytics',
				'Inbox for comments',
				'API, MCP and CLI with {essentialsKeys} API keys',
				'{essentialsStorage} of media',
				'1 user'
			],
			cta: 'Get started'
		},
		team: {
			name: 'Team',
			tagline: 'For teams that plan, review and publish together.',
			listLabel: 'Everything in Essentials, plus:',
			features: [
				'{teamChannels} channels',
				'Unlimited team members',
				'Access levels',
				'Content approval',
				'Several workspaces',
				'{teamPosts} posts a month on X',
				'{teamKeys} API keys and more API requests',
				'{teamStorage} of media'
			],
			cta: 'Get started'
		},
		agency: {
			name: 'Agency',
			tagline: 'For agencies and brands with many channels.',
			listLabel: 'Everything in Team, plus:',
			features: [
				'{agencyChannels} channels',
				'{agencyPosts} posts a month on X',
				'{agencyKeys} API keys and the most API requests',
				'{agencyStorage} of media'
			],
			cta: 'Get started'
		}
	},
	compare: {
		title: 'Compare what each plan includes',
		lede: 'Every network, AI agents, the API, the inbox and analytics are on every plan. The plans differ in channels, people and workspaces.',
		feature: 'Feature',
		from: '{price} a month',
		included: 'Included',
		notIncluded: 'Not included',
		values: {
			unlimited: 'Unlimited',
			several: 'Several'
		},
		groups: {
			create: {
				name: 'Create',
				rows: {
					ideas: 'Ideas board',
					tags: 'Tags',
					templates: 'Post templates',
					drafts: 'Drafts'
				}
			},
			publish: {
				name: 'Publish',
				rows: {
					channels: 'Channels',
					networks: 'Every network, X included',
					posts: 'Scheduled posts and threads',
					xPosts: 'Posts a month on X',
					calendar: 'Calendar with drag and drop',
					queue: 'A queue and posting times for each channel',
					versions: 'A version of each post for each channel',
					firstComment: 'First comment scheduling',
					shortLinks: 'Short links with click tracking',
					groups: 'Channel groups',
					media: 'Media storage'
				}
			},
			community: {
				name: 'Inbox',
				rows: {
					inbox: 'Reply to comments in one inbox',
					xReplies: 'Replies a month read from X',
					savedReplies: 'Saved replies',
					score: 'Comment score'
				}
			},
			insights: {
				name: 'Analytics',
				rows: {
					insights: 'Channel and post analytics',
					reports: 'PDF and Markdown reports',
					goal: 'Posting goal and streak'
				}
			},
			collaborate: {
				name: 'Collaborate',
				rows: {
					users: 'Users',
					access: 'Access levels',
					approval: 'Content approval',
					workspaces: 'Workspaces'
				}
			},
			agents: {
				name: 'AI agents and developers',
				rows: {
					mcp: 'MCP server for Claude, ChatGPT, Cursor and more',
					api: 'REST API and TypeScript SDK',
					apiKeys: 'API keys per person',
					apiRequests: 'API requests a month, with every channel connected',
					cli: 'CLI and n8n node',
					webhooks: 'Webhooks'
				}
			},
			support: {
				name: 'Support',
				rows: {
					email: 'Email support'
				}
			}
		}
	},
	faq: {
		title: 'Frequently asked questions',
		items: [
			{
				question: 'Is PostMovo free?',
				answer: [
					'Signing up, connecting channels and writing posts costs nothing. Publishing is free for the first {trial} days; after that, plans start at {price} a month for {essentialsChannels} channels.'
				]
			},
			{
				question: 'Is there a free trial?',
				answer: [
					'Yes, every plan is free for the first {trial} days. You enter your card when you choose a plan, nothing is charged that day, and we email you before the first payment. Cancel before then and you pay nothing.'
				]
			},
			{
				question: 'What counts as a channel?',
				answer: [
					'Each account you post to: a YouTube channel, a TikTok account, a Facebook Page. Three YouTube channels count as three.'
				]
			},
			{
				question: 'Which plan do I need?',
				answer: [
					'Essentials is for one person with up to {essentialsChannels} channels. Team adds unlimited team members, access levels, content approval and several workspaces, with {teamChannels} channels. Agency is the same for up to {agencyChannels} channels.'
				]
			},
			{
				question: 'What if I need more channels?',
				answer: [
					'Move to the next plan in Settings whenever you like. You only pay the difference for the rest of the period.'
				]
			},
			{
				question: 'Can I swap channels later?',
				answer: [
					'Yes. Disconnect one and connect another whenever you like. Only the channels connected at the same time count.'
				]
			},
			{
				question: 'Is there a limit on posts?',
				answer: [
					'Only on X, because X charges for every post. Essentials includes {essentialsPosts} a month there, Team {teamPosts} and Agency {agencyPosts}; a trial includes {trialPosts}. X charges more for posts with a link, so those come as a pack: {linkPrice} for {linkPosts}.'
				]
			},
			{
				question: 'Are AI agents included?',
				answer: [
					'Yes, on every plan. The MCP server, CLI and API have no separate charge, so Claude, ChatGPT or any agent can schedule for you.'
				]
			},
			{
				question: 'Should I pay monthly or yearly?',
				answer: [
					'Either works. With yearly billing you pay {paid} months for a full year, so Essentials is {yearly} a year.'
				]
			},
			{
				question: 'Who handles sales tax and VAT?',
				answer: [
					'Payments are handled by our reseller, who also takes care of sales tax and VAT. Cancel any time from Settings.'
				]
			},
			{
				question: 'Do you offer refunds?',
				answer: ['Yes. The refund policy below explains when and how.']
			}
		]
	},
	refund: 'Read the refund policy'
};

export default pricing;
