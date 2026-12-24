import type en from '../en/pricing';

// Pricing page texts. Words in braces are filled in by the page (`{free}`, `{price}`, `{total}`,
// `{essentials}`, `{team}`, `{count}`, `{months}`, `{paid}`, `{first}`, `{posts}`, `{trial}`,
// `{cta}`, `{plan}`). Prices arrive with their currency sign ("$5"), so never type a number or a
// sign next to one. Essentials and Team stay in English; Free is 免费版.
const pricing: typeof en = {
	meta: {
		title: 'PostMovo 价格：{free} 个渠道免费，之后每个渠道每月 {price}',
		description:
			'PostMovo 最多 {free} 个渠道免费。之后 Essentials 每个渠道每月 {essentials}，Team 每个渠道每月 {team}；按年付费可省 {months} 个月。'
	},
	// One sentence other pages quote when they mention the price.
	line: 'PostMovo 最多 {free} 个渠道免费。付费版每个渠道每月 {price} 起，按年付费则为 {yearly} 起。',
	hero: {
		// The words in square brackets get the hand-drawn underline. Keep one bracketed part.
		title: '[价格]跟着渠道数量走',
		text: '最多 {free} 个渠道，免费起步。超出后按已连接的渠道付费，渠道越多，单价越低。'
	},
	controls: {
		plans: '版本',
		channelCount: '渠道数量',
		fewer: '减少渠道',
		more: '增加渠道',
		oneChannel: '1 个渠道',
		channels: '{count} 个渠道',
		billing: '付费周期',
		monthly: '按月',
		yearly: '按年',
		save: '省 {months} 个月'
	},
	plans: {
		recommended: '推荐',
		freeSub: '最多 {free} 个渠道',
		perMonth: '/月',
		billedYearly: '按年付费，共 {total}',
		billedMonthly: '按月付费',
		// Read by screen readers on each card's button: "Get started on the Team plan".
		ctaLabel: '{cta}（版本：{plan}）',
		note: '每个账号都从免费版开始。Team 可免费试用 {trial} 天，无需绑卡。需要更多渠道或想带上团队时，在应用内升级即可。',
		free: {
			name: '免费',
			tagline: '适合刚起步、想把关心的渠道都试一遍的你。',
			listLabel: '包含：',
			features: [
				'最多 {free} 个渠道，不含 X',
				'日历和队列排期',
				'每个渠道 {posts} 条定时帖子',
				'1 个定时帖子串',
				'{ideas} 条灵感，以及标签和模板',
				'互动收件箱',
				'洞察',
				'通过 MCP 接入 AI 智能体',
				'REST API、CLI 和 SDK，含 1 个 API 密钥',
				'1 位用户'
			],
			cta: '免费开始使用'
		},
		essentials: {
			name: 'Essentials',
			tagline: '适合要发布到更多渠道的创作者和企业。',
			listLabel: '包含免费版的全部功能，另加：',
			features: [
				'付费多少个渠道，就能连接多少个',
				'X 渠道',
				'定时帖子、帖子串和灵感数量不限',
				'渠道分组',
				'1 位用户',
				'{essentialsKeys} 个 API 密钥，API 请求额度更高'
			],
			cta: '开始使用'
		},
		team: {
			name: 'Team',
			tagline: '适合一起规划、审核和发布的团队与代理机构。',
			listLabel: '包含 Essentials 版的全部功能，另加：',
			features: [
				'团队成员数量不限',
				'权限级别',
				'内容审批',
				'多个工作区',
				'{teamKeys} 个 API 密钥，API 请求额度最高'
			],
			cta: '开始使用'
		}
	},
	volume: {
		title: '渠道越多，单价越低',
		text: '最初的几个渠道按全价计费。超过 {first} 个渠道后，每新增一个渠道都更便宜，所以渠道越多，平均单价越低。表中是按月付费时每个渠道每月的价格；按年付费可省 {months} 个月。',
		channels: '渠道',
		each: '每个 {price}'
	},
	compare: {
		title: '对比各版本包含的功能',
		lede: 'AI 智能体、API、收件箱和洞察，所有版本都有。付费版增加更多渠道、发布进阶功能和团队协作。',
		feature: '功能',
		from: '每个渠道每月 {price}',
		included: '包含',
		notIncluded: '不包含',
		values: {
			upTo: '最多 {free} 个',
			perChannel: '按渠道付费',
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
					xChannels: 'X 渠道',
					posts: '每个渠道的定时帖子数',
					threads: '定时帖子串',
					calendar: '可拖放的日历',
					queue: '每个渠道各自的队列和发布时间',
					versions: '每条帖子在各渠道有独立版本',
					firstComment: '首条评论定时发布',
					shortLinks: '带点击统计的短链接',
					groups: '渠道分组',
					media: '媒体库'
				}
			},
			community: {
				name: '互动',
				rows: {
					inbox: '在一个收件箱里回复评论',
					savedReplies: '快捷回复',
					score: '评论评分'
				}
			},
			insights: {
				name: '洞察',
				rows: {
					insights: '渠道和帖子洞察',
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
					apiRequests: '每个渠道每月的 API 请求数（最多按 10 个渠道累加）',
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
					'免费。免费版可以连接最多 {free} 个渠道并定时发帖，不花一分钱。付费版每个渠道每月 {price} 起，按年付费则为 {yearly} 起。'
				]
			},
			{
				question: '有免费试用吗？',
				answer: [
					'有。每个账号都可以在应用内开启一次 {trial} 天的 Team 版试用，无需绑卡。试用结束后会回到免费版：渠道保持连接，但前 {free} 个之外的渠道会被锁定，升级后才能解锁。'
				]
			},
			{
				question: '什么算一个渠道？',
				answer: [
					'你发帖的每个账号都算一个渠道：一个 YouTube 频道、一个 TikTok 账号、一个 Facebook 公共主页。三个 YouTube 频道就算三个渠道。'
				]
			},
			{
				question: '渠道增多后，价格怎么变？',
				answer: [
					'前 {first} 个渠道按全价计费，之后每个渠道都更便宜。本页的表格列出了各渠道数量区间的单价。'
				]
			},
			{
				question: '按月付好，还是按年付好？',
				answer: [
					'都可以。按年付费只收 {paid} 个月的费用就能用一整年：Essentials 每个渠道折合每月 {yearly}，按月付费则是 {price}。'
				]
			},
			{
				question: 'Essentials 和 Team 有什么区别？',
				answer: [
					'Essentials 适合个人使用。Team 增加了不限数量的团队成员、权限级别、内容审批和多个工作区。'
				]
			},
			{
				question: '之后可以增减渠道吗？',
				answer: ['可以。套餐里的渠道数量随时可以增减，价格会跟着变化。']
			},
			{
				question: '包含 AI 智能体吗？',
				answer: [
					'包含，所有版本都有，免费版也不例外。MCP 服务器、CLI 和 API 不另收费，Claude、ChatGPT 或任何智能体都能替你排期。'
				]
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
