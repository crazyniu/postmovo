// Pricing page texts. Words in braces are filled in by the page (`{free}`, `{price}`, `{total}`,
// `{essentials}`, `{team}`, `{count}`, `{months}`, `{paid}`, `{first}`, `{posts}`, `{trial}`,
// `{cta}`, `{plan}`): keep them as they are in every language. Prices arrive with their currency
// sign ("$5"), so never type a number or a sign next to one. Essentials, Team and product names
// stay in English; the Free plan's `name` is the language's own word for it.
const pricing = {
	meta: {
		title: 'PostMovo pricing: free for {free} channels, then {price} per channel',
		description:
			'PostMovo is free for up to {free} channels. After that, Essentials costs {essentials} and Team {team} per channel a month, and yearly billing saves {months} months.'
	},
	// One sentence other pages quote when they mention the price.
	line: 'PostMovo is free for up to {free} channels. Paid plans start at {price} per channel a month, or {yearly} with yearly billing.',
	hero: {
		// The words in square brackets get the hand-drawn underline. Keep one bracketed part.
		title: '[Pricing] that follows your channels',
		text: 'Start free with up to {free} channels. After that you pay per connected channel, and each extra channel costs less.'
	},
	controls: {
		plans: 'Plans',
		channelCount: 'Number of channels',
		fewer: 'Fewer channels',
		more: 'More channels',
		oneChannel: '1 channel',
		channels: '{count} channels',
		billing: 'Billing frequency',
		monthly: 'Monthly',
		yearly: 'Yearly',
		save: 'Save {months} months'
	},
	plans: {
		recommended: 'Recommended',
		freeSub: 'Up to {free} channels',
		perMonth: '/month',
		billedYearly: '{total} billed yearly',
		billedMonthly: 'billed monthly',
		// Read by screen readers on each card's button: "Get started on the Team plan".
		ctaLabel: '{cta} on the {plan} plan',
		note: 'Every account starts on Free. You can try Team free for {trial} days, without a card. Upgrade in the app when you need more channels or want to bring your team.',
		free: {
			name: 'Free',
			tagline: 'For getting started and trying every channel you care about.',
			listLabel: 'Included:',
			features: [
				'Up to {free} channels, X not included',
				'Calendar and queue scheduling',
				'{posts} scheduled posts per channel',
				'1 scheduled thread',
				'{ideas} ideas, plus tags and templates',
				'Community inbox',
				'Insights',
				'AI agents over MCP',
				'REST API, CLI and SDK with 1 API key',
				'1 user'
			],
			cta: 'Get started for free'
		},
		essentials: {
			name: 'Essentials',
			tagline: 'For creators and businesses that publish to more channels.',
			listLabel: 'Everything in Free, plus:',
			features: [
				'As many channels as you pay for',
				'X channels',
				'Unlimited scheduled posts, threads and ideas',
				'Channel groups',
				'1 user',
				'{essentialsKeys} API keys and more API requests'
			],
			cta: 'Get started'
		},
		team: {
			name: 'Team',
			tagline: 'For teams and agencies that plan, review and publish together.',
			listLabel: 'Everything in Essentials, plus:',
			features: [
				'Unlimited team members',
				'Access levels',
				'Content approval',
				'Several workspaces',
				'{teamKeys} API keys and the most API requests'
			],
			cta: 'Get started'
		}
	},
	volume: {
		title: 'Each extra channel costs less',
		text: 'Your first channels are charged at the full rate. Past {first} channels, every channel you add is cheaper, so the average price per channel falls as you grow. Rates are per channel per month on monthly billing; yearly billing takes {months} months off.',
		channels: 'Channels',
		each: '{price} each'
	},
	compare: {
		title: 'Compare what each plan includes',
		lede: 'AI agents, the API, the inbox and Insights are on every plan. Paid plans add channels, publishing extras and teamwork.',
		feature: 'Feature',
		from: '{price} per channel a month',
		included: 'Included',
		notIncluded: 'Not included',
		values: {
			upTo: 'Up to {free}',
			perChannel: 'Pay per channel',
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
					xChannels: 'X channels',
					posts: 'Scheduled posts per channel',
					threads: 'Scheduled threads',
					calendar: 'Calendar with drag and drop',
					queue: 'A queue and posting times for each channel',
					versions: 'A version of each post for each channel',
					firstComment: 'First comment scheduling',
					shortLinks: 'Short links with click tracking',
					groups: 'Channel groups',
					media: 'Media library'
				}
			},
			community: {
				name: 'Community',
				rows: {
					inbox: 'Reply to comments in one inbox',
					savedReplies: 'Saved replies',
					score: 'Comment score'
				}
			},
			insights: {
				name: 'Insights',
				rows: {
					insights: 'Channel and post insights',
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
					apiRequests: 'API requests a month for each of the first 10 channels',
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
					'Yes. The Free plan lets you connect up to {free} channels and schedule posts at no cost. Paid plans start at {price} per channel a month, or {yearly} with yearly billing.'
				]
			},
			{
				question: 'Is there a free trial?',
				answer: [
					'Yes. Every account can start a {trial}-day trial of the Team plan from inside the app, once, without a card. When it ends you are back on Free: your channels stay connected, and the ones past the first {free} are locked until you upgrade.'
				]
			},
			{
				question: 'What counts as a channel?',
				answer: [
					'Each account you post to: a YouTube channel, a TikTok account, a Facebook Page. Three YouTube channels count as three.'
				]
			},
			{
				question: 'How does the price change with more channels?',
				answer: [
					'The first {first} channels are charged at the full rate, and every channel after that costs less. The table on this page lists the rate for each band of channels.'
				]
			},
			{
				question: 'Should I pay monthly or yearly?',
				answer: [
					'Either works. With yearly billing you pay {paid} months for a full year, so an Essentials channel comes to {yearly} a month instead of {price}.'
				]
			},
			{
				question: 'What is the difference between Essentials and Team?',
				answer: [
					'Essentials is for one person. Team adds unlimited team members, access levels, content approval and several workspaces.'
				]
			},
			{
				question: 'Can I add or remove channels later?',
				answer: [
					'Yes. Add or remove channels on your plan whenever you like, and the price changes with their number.'
				]
			},
			{
				question: 'Are AI agents included?',
				answer: [
					'Yes, on every plan, Free included. The MCP server, CLI and API have no separate charge, so Claude, ChatGPT or any agent can schedule for you.'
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
