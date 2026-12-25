import type en from '../en/home';

// Home page texts. `{count}`, `{trial}`, `{channels}`, `{mcpUrl}` and `{pricing}` are filled in by
// the page.
const home: typeof en = {
	meta: {
		title: '多平台发布工具：社交媒体定时发布，{trial} 天免费 - PostMovo',
		description:
			'在一个日历上把帖子和视频定时发布到 {count} 个社交平台，可以自己动手，也可以交给 ChatGPT 和 Claude。前 {trial} 天免费。'
	},
	hero: {
		title: '[一个地方]，搞定社交媒体的排期和发布',
		sub: '帖子写一次，排进 {count} 个平台的队列，回复评论，看清什么内容有效。可以自己来，也可以交给 ChatGPT 或 Claude。',
		cta: '免费开始使用',
		note: '前 {trial} 天免费',
		channelsLabel: '支持的渠道'
	},
	film: {
		watch: '观看视频',
		title: '{seconds} 秒看懂 PostMovo',
		description:
			'一支没有旁白的短片：帖子写一次，为每个平台调整，在一个日历上发往所有平台；让 AI 助手安排视频、回复评论，在手机上也能操作；看清什么有效，还能部署在自己的服务器上。'
	},
	core: {
		heading: '核心功能',
		learnMore: '了解更多',
		publish: {
			label: '发布',
			title: '规划一周，按时发布',
			text: '在一个日历上看到所有帖子。为每个渠道设置各自的队列和发布时间，PostMovo 会准时发布。'
		},
		create: {
			label: '创作',
			title: '留住每个灵感，把最好的变成帖子',
			text: '灵感一来就存下来，打上标签，准备好了再变成帖子。'
		},
		community: {
			label: '互动',
			title: '在一个地方回复评论',
			text: '在一个列表里查看并回复各渠道的评论，每周都会被问到的问题，用快捷回复就能搞定。'
		},
		insights: {
			label: '数据',
			title: '看清什么内容有效',
			text: '了解渠道和帖子的表现，找出效果好的内容，需要时导出一份报告。'
		}
	},
	more: {
		heading: '还有更多',
		collaborate: {
			title: '协作',
			text: '把团队带进同一个工作区并分配角色，帖子发出前先等审批。'
		},
		agents: {
			title: 'AI 助手',
			text: '连接 ChatGPT、Claude、Cursor 等助手，它们会在你的工作区里起草并排期帖子。'
		},
		api: {
			title: 'API 与自动化',
			text: 'REST API、Webhook、TypeScript SDK、CLI 和 n8n 节点，想自动化的都能自动化。'
		}
	},
	channels: {
		title: '连接你的渠道'
	},
	assistant: {
		eyebrow: 'MCP · API · 智能体',
		title: '在 [AI 助手]里规划和发帖',
		text: '把 PostMovo 连接到 ChatGPT 或 Claude，在对话里就能管理发帖。连接时由你决定开放一个工作区还是全部工作区。',
		askLabel: '提问：',
		ask: '“这个月我表现最好的帖子是哪些？”助手会从 PostMovo 读取数据。',
		planLabel: '规划：',
		plan: '把效果好的内容变成下周的帖子。',
		postLabel: '发布：',
		post: '帖子会按你设定的时间进入队列。',
		learnMore: '了解更多',
		docs: '阅读文档',
		chatPrompt: '把这周的三条 Shorts 排到 YouTube、TikTok 和 Instagram，每天一条，下午 6 点发布。',
		chatReply:
			'搞定。我找到了你的三个视频，为每个平台各写了一段文案，并排在周一、周三和周五下午 6:00 发布。YouTube 的请在 PostMovo 里批准一下。',
		chatDone: '已在 PostMovo 中排期',
		chatApp: {
			using: '正在使用 PostMovo',
			newChat: '新聊天',
			search: '搜索聊天',
			library: '库',
			ask: '有问题，尽管问'
		}
	},
	youtube: {
		title: '每个 YouTube 视频和每条回复都由你批准',
		text: 'PostMovo 使用 YouTube API Services 发布你的视频，并显示视频的评论和数据。你批准之前，什么都不会发到 YouTube。',
		approve: {
			title: '每个视频你都先看过',
			text: '你登录 PostMovo，检查视频、标题和设置，再自己安排时间或发布。评论的每条回复也由你自己发送。'
		},
		assistants: {
			title: 'AI 助手和应用要先问你',
			text: 'ChatGPT、Claude、API、CLI 或 n8n 为 YouTube 安排的内容，都要等你在 PostMovo 里批准才会发出。视频、文字或设置有改动时，会再请你批准一次。'
		},
		data: {
			title: '谁能看你的数据由你决定',
			text: '只有你允许连接的助手或应用，才能在你选定的工作区里看到你的 YouTube 频道、评论和数据。你随时可以取消它的权限。'
		},
		privacy: '阅读隐私政策',
		docs: '了解批准流程'
	},
	resources: {
		eyebrow: '资源',
		title: '学习、开发、获取帮助',
		text: '把帖子发得更好的指南、在 PostMovo 上开发用的文档，还有需要时找得到的帮助。'
	},
	facts: {
		eyebrow: '没有意外',
		title: '数字先说清楚',
		text: '注册之前，先看 PostMovo 覆盖什么、要花多少钱。',
		button: '查看价格',
		networks: '个可发布的平台',
		assistants: '款可连接的 AI 助手与智能体',
		trial: '天免费试用',
		price: '每月，含 {essentialsChannels} 个渠道；按年付费为每年 {yearly}'
	},
	cta: {
		title: '让社交媒体[按时发布]',
		note: '前 {trial} 天免费，注册无需信用卡。'
	},
	faq: {
		title: '常见问题',
		items: [
			{
				question: 'PostMovo 是什么？',
				answer: [
					'PostMovo 是一款社交媒体排期工具。帖子写一次，选好渠道，它就会按计划逐一发布。评论和数据也会回到同一个地方。',
					'你也可以让 ChatGPT、Claude 这样的 AI 助手替你规划、撰写和排期帖子。所有内容都汇总在一个日历上。'
				]
			},
			{
				question: 'PostMovo 支持哪些社交平台？',
				answer: [
					'PostMovo 可以发布到 {channels}。',
					'其中 {live} 个现在就能连接，包括 YouTube、Discord、Bluesky、Mastodon、Tumblr 和 WordPress。其他平台会在审核通过我们的应用后陆续开放。'
				]
			},
			{
				question: '可以把同一内容同时发到多个平台吗？',
				answer: [
					'可以。帖子写一次，选好渠道，PostMovo 会为每个渠道生成各自的版本，发布前你可以按平台修改文案、媒体或设置。'
				]
			},
			{
				question: 'ChatGPT、Claude 这类 AI 助手可以通过 PostMovo 发帖吗？',
				answer: [
					'可以。在助手里添加一个 MCP URL（{mcpUrl}），登录 PostMovo，然后允许它使用一个工作区或全部工作区。之后助手就能列出你的渠道、起草帖子、安排发布并汇报效果。',
					'YouTube 的每个视频和每条评论回复，都要等你在 PostMovo 里批准才会发出。'
				]
			},
			{
				question: 'PostMovo 提供 API 和 Webhook 吗？',
				answer: [
					'提供。每个账号都包含用于帖子、媒体和渠道的 REST API，用于帖子和渠道事件的 Webhook，以及 TypeScript SDK、CLI 和 n8n 节点。',
					'通过 API 发往 YouTube 的视频和回复，也要等你在 PostMovo 里批准才会发出。'
				]
			},
			{
				question: 'PostMovo 提供哪些数据分析？',
				answer: [
					'“数据”会展示每条帖子和每个渠道的浏览量、互动量、粉丝数等数据，全部来自各平台的官方 API。你可以导出 PDF 报告，也可以把摘要作为帖子分享出去。'
				]
			},
			{
				question: '可以和团队一起用吗？',
				answer: [
					'可以。Team 和 Agency 套餐包含不限数量的团队成员、权限级别和内容审批，帖子可以先等审核再发出。'
				]
			},
			{
				question: 'PostMovo 多少钱？',
				answer: ['{pricing}']
			}
		]
	}
};

export default home;
