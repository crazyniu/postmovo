import type en from '../en/pricing';

// Pricing page texts. Words in braces are filled in by the page (`{price}`, `{yearly}`,
// `{essentialsChannels}`, `{trial}`, `{count}`, `{total}`, `{cta}`, `{plan}` and the like): keep them as
// they are in every language. Prices arrive with their currency sign ("$19"), so never type a number
// or a sign next to one. Essentials, Team, Agency and product names stay in English.
const pricing: typeof en = {
	meta: {
		title: 'PostMovo 价格：{essentialsChannels} 个渠道每月 {price} 起',
		description:
			'Essentials 每月 {essentials}，含 {essentialsChannels} 个渠道；Team 每月 {team}，含 {teamChannels} 个；Agency 每月 {agency}，含 {agencyChannels} 个。前 {trial} 天免费，按年付费可省 {months} 个月。'
	},
	// One sentence other pages quote when they mention the price.
	line: '套餐每月 {price} 起，按年付费为每年 {yearly}，含 {essentialsChannels} 个渠道。每个套餐前 {trial} 天都免费。',
	hero: {
		// The words in square brackets get the hand-drawn underline. Keep one bracketed part.
		title: '所有渠道，[一个固定价]',
		text: '选一个渠道数够用的套餐就行。所有平台、队列和 AI 智能体每个套餐都有，前 {trial} 天免费。'
	},
	controls: {
		plans: '套餐',
		channels: '{count} 个渠道',
		billing: '付费周期',
		monthly: '按月',
		yearly: '按年',
		save: '省 {months} 个月'
	},
	plans: {
		recommended: '推荐',
		perMonth: '/月',
		billedYearly: '按年付费，共 {total}',
		billedMonthly: '按月付费',
		// Read by screen readers on each card's button: "Get started on the Team plan".
		ctaLabel: '{cta}（套餐：{plan}）',
		// Under the cards while plans are not on sale yet, and from the day they are.
		before:
			'付费套餐即将开放。在此之前，新账号可以免费使用 {free} 个渠道，还能试用 Team {trial} 天，无需绑卡。',
		note: '注册、连接渠道和写帖子都免费，也不用绑卡。第一条帖子要发出时，再选套餐。',
		essentials: {
			name: 'Essentials',
			tagline: '适合一个人运营几个渠道。',
			listLabel: '包含：',
			features: [
				'{essentialsChannels} 个渠道',
				'所有平台，包括 X',
				'定时帖子和帖子串数量不限',
				'X 每月 {essentialsPosts} 条帖子',
				'灵感数量不限',
				'数据',
				'互动收件箱',
				'API、MCP 和 CLI，含 {essentialsKeys} 个 API 密钥',
				'{essentialsStorage} 媒体空间',
				'1 位用户'
			],
			cta: '开始使用'
		},
		team: {
			name: 'Team',
			tagline: '适合一起规划、审核和发布的团队。',
			listLabel: '包含 Essentials 的全部功能，另加：',
			features: [
				'{teamChannels} 个渠道',
				'团队成员数量不限',
				'权限级别',
				'内容审批',
				'多个工作区',
				'X 每月 {teamPosts} 条帖子',
				'{teamKeys} 个 API 密钥，API 请求额度更高',
				'{teamStorage} 媒体空间'
			],
			cta: '开始使用'
		},
		agency: {
			name: 'Agency',
			tagline: '适合渠道很多的代理机构和品牌。',
			listLabel: '包含 Team 的全部功能，另加：',
			features: [
				'{agencyChannels} 个渠道',
				'X 每月 {agencyPosts} 条帖子',
				'{agencyKeys} 个 API 密钥，API 请求额度最高',
				'{agencyStorage} 媒体空间'
			],
			cta: '开始使用'
		}
	},
	compare: {
		title: '对比各套餐包含的功能',
		lede: '所有平台、AI 智能体、API、收件箱和数据分析，每个套餐都有。区别在于渠道、人数和工作区的数量。',
		feature: '功能',
		from: '每月 {price}',
		included: '包含',
		notIncluded: '不包含',
		values: {
			unlimited: '不限',
			several: '多个'
		},
		groups: {
			create: {
				name: '创作',
				rows: {
					ideas: '灵感看板',
					tags: '标签',
					templates: '帖子模板',
					drafts: '草稿'
				}
			},
			publish: {
				name: '发布',
				rows: {
					channels: '渠道',
					networks: '所有平台，包括 X',
					posts: '定时帖子和帖子串',
					xPosts: 'X 每月帖子数',
					calendar: '可拖放的日历',
					queue: '每个渠道各自的队列和发布时间',
					versions: '每条帖子在各渠道有独立版本',
					firstComment: '首条评论定时发布',
					shortLinks: '带点击统计的短链接',
					groups: '渠道分组',
					media: '媒体空间'
				}
			},
			community: {
				name: '互动',
				rows: {
					inbox: '在一个收件箱里回复评论',
					xReplies: 'X 每月读取回复数',
					savedReplies: '快捷回复',
					score: '评论评分'
				}
			},
			insights: {
				name: '数据',
				rows: {
					insights: '渠道和帖子数据',
					reports: 'PDF 和 Markdown 报告',
					goal: '发布目标和连续发布记录'
				}
			},
			collaborate: {
				name: '协作',
				rows: {
					users: '用户',
					access: '权限级别',
					approval: '内容审批',
					workspaces: '工作区'
				}
			},
			agents: {
				name: 'AI 智能体与开发者',
				rows: {
					mcp: '适用于 Claude、ChatGPT、Cursor 等的 MCP 服务器',
					api: 'REST API 和 TypeScript SDK',
					apiKeys: '每人的 API 密钥数',
					apiRequests: '每月 API 请求数（渠道全部连接时）',
					cli: 'CLI 和 n8n 节点',
					webhooks: 'Webhook'
				}
			},
			support: {
				name: '支持',
				rows: {
					email: '邮件支持'
				}
			}
		}
	},
	faq: {
		title: '常见问题',
		items: [
			{
				question: 'PostMovo 免费吗？',
				answer: [
					'注册、连接渠道和写帖子都不花钱。发布在前 {trial} 天也免费；之后套餐每月 {price} 起，含 {essentialsChannels} 个渠道。'
				]
			},
			{
				question: '有免费试用吗？',
				answer: [
					'有，每个套餐前 {trial} 天都免费。选套餐时填写银行卡，当天不扣款，首次扣款前我们会发邮件提醒。在那之前取消，就完全不用付费。'
				]
			},
			{
				question: '什么算一个渠道？',
				answer: [
					'你发帖的每个账号都算一个渠道：一个 YouTube 频道、一个 TikTok 账号、一个 Facebook 公共主页。三个 YouTube 频道就算三个渠道。'
				]
			},
			{
				question: '我该选哪个套餐？',
				answer: [
					'Essentials 适合一个人使用，最多 {essentialsChannels} 个渠道。Team 增加了不限数量的团队成员、权限级别、内容审批和多个工作区，含 {teamChannels} 个渠道。Agency 功能相同，最多 {agencyChannels} 个渠道。'
				]
			},
			{
				question: '渠道不够用怎么办？',
				answer: ['随时可以在“设置”中换到更高的套餐，只需补上剩余周期的差价。']
			},
			{
				question: '之后可以换渠道吗？',
				answer: ['可以。随时断开一个，再连接另一个。只计算同时连接着的渠道。']
			},
			{
				question: '帖子数量有限制吗？',
				answer: [
					'只有 X 有限制，因为 X 按每条帖子收费。在 X 上，Essentials 每月 {essentialsPosts} 条，Team {teamPosts} 条，Agency {agencyPosts} 条，试用期间 {trialPosts} 条。X 对带链接的帖子收费更高，所以单独按包出售：{linkPrice} 可发 {linkPosts} 条。'
				]
			},
			{
				question: '包含 AI 智能体吗？',
				answer: [
					'包含，每个套餐都有。MCP 服务器、CLI 和 API 不另收费，Claude、ChatGPT 或任何智能体都能替你排期。'
				]
			},
			{
				question: '按月付好，还是按年付好？',
				answer: ['都可以。按年付费只收 {paid} 个月的费用就能用一整年，Essentials 每年 {yearly}。']
			},
			{
				question: '销售税和增值税由谁处理？',
				answer: ['付款由我们的经销商处理，销售税和增值税也由其负责。你可以随时在“设置”中取消订阅。']
			},
			{
				question: '可以退款吗？',
				answer: ['可以。下方的退款政策说明了退款的条件和方式。']
			}
		]
	},
	refund: '查看退款政策'
};

export default pricing;
