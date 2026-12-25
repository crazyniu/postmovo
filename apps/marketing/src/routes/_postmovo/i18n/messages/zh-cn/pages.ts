import type en from '../en/pages';

// Browser-tab and search texts of the feature and channel pages, and the words for what each
// channel publishes. `{count}`, `{name}` (a channel's name, always Latin letters), `{trial}`,
// `{formats}` and `{formatsText}` are filled in by the page.
//
// Every `formats` entry ends in a Chinese character, and sentences place `{formats}` /
// `{formatsText}` at the start, after punctuation or after "{name} ", so the spacing between
// Chinese and Latin text stays right for every channel. Keep both habits when editing.
const pages: typeof en = {
	// The first step of a breadcrumb trail.
	home: '首页',
	features: {
		publish: {
			title: '社交媒体日历与定时发布工具 - PostMovo',
			description:
				'在可拖放的日历上规划一周的帖子，为每个渠道设置各自的队列和发布时间，在一个地方发布到所有平台。'
		},
		create: {
			title: '社交媒体内容灵感看板 - PostMovo',
			description:
				'把帖子灵感存到看板上，打上标签，复用模板，准备好了再把最好的灵感变成各渠道的版本。'
		},
		community: {
			title: '社交媒体评论收件箱 - PostMovo',
			description:
				'在一个收件箱里查看并回复各渠道的评论，每周都会被问到的问题用快捷回复搞定，不让任何提问一等好几天。'
		},
		insights: {
			title: '社交媒体数据分析与报告 - PostMovo',
			description:
				'查看各渠道的浏览量、互动量、粉丝数和观看时长，给帖子排序找出效果好的内容，并导出 PDF 或 Markdown 报告。'
		},
		collaborate: {
			title: '社交媒体团队协作与审批 - PostMovo',
			description:
				'邀请团队加入，决定谁来写、谁来审批，在一个共享工作区里，每条帖子发出前都先审核。'
		}
	},
	featuresIndex: {
		title: '社交媒体管理工具：全部功能 - PostMovo',
		description:
			'PostMovo 的全部功能：内容日历、灵感看板、评论收件箱、数据分析与报告、审批流程、AI 智能体和 API。'
	},
	// The page that lists every channel.
	channels: {
		title: '一次发布到所有社交平台：支持 {count} 个平台 - PostMovo',
		description:
			'帖子写一次，按平台调整内容，一次定时发布到 YouTube、TikTok、Bluesky、Mastodon、Discord、Telegram 等社交平台。'
	},
	// The page about the MCP server.
	mcp: {
		title: '面向 AI 智能体的社交媒体 MCP 服务器 - PostMovo',
		description:
			'通过 PostMovo 的 MCP 服务器，Claude、ChatGPT、Cursor、Codex 和任何 MCP 客户端都能排期和发布帖子。粘贴一个网址并登录即可，不用 API 密钥。'
	},
	// One channel's page. A channel with Insights uses `descriptionWithInsights`.
	channel: {
		title: '{name} 排期工具：{formats}定时发布 - PostMovo',
		titleShort: '{name} 定时发布工具，{trial} 天免费 - PostMovo',
		description:
			'在一个日历上定时发布 {name} {formatsText}，草稿交给 AI 智能体来写。前 {trial} 天免费。',
		descriptionWithInsights:
			'在一个日历上定时发布 {name} {formatsText}，草稿交给 AI 智能体来写，再到“数据”里看清什么内容有效。前 {trial} 天免费。'
	},
	// What each channel publishes, in the words the networks use in Simplified Chinese. `title`
	// and `text` are the same here: Chinese has no capitals to tell them apart.
	formats: {
		facebook: { title: '帖子、Reels 和快拍', text: '帖子、Reels 和快拍' },
		instagram: {
			title: '帖子、Reels、轮播和快拍',
			text: '帖子、Reels、轮播和快拍'
		},
		threads: { title: '帖子、帖子串和轮播', text: '帖子、帖子串和轮播' },
		linkedin: { title: '帖子、文档和投票', text: '帖子、文档和投票' },
		bluesky: { title: '帖子、帖子串和视频', text: '帖子、帖子串和视频' },
		x: { title: '帖子、帖子串和投票', text: '帖子、帖子串和投票' },
		tiktok: { title: '视频和图片轮播', text: '视频和图片轮播' },
		youtube: { title: '视频和 Shorts 短视频', text: '视频和 Shorts 短视频' },
		googlebusiness: { title: '动态、优惠和活动', text: '动态、优惠和活动' },
		pinterest: { title: 'Pin 图和视频 Pin 图', text: 'Pin 图和视频 Pin 图' },
		mastodon: { title: '帖子和帖子串', text: '帖子和帖子串' },
		discord: { title: '频道公告', text: '频道公告' },
		telegram: { title: '频道帖子', text: '频道帖子' },
		slack: { title: '频道消息', text: '频道消息' },
		tumblr: { title: '文字、图片和视频', text: '文字、图片和视频' },
		wordpress: { title: '博客文章', text: '博客文章' },
		devto: { title: '文章', text: '文章' },
		nostr: { title: '笔记和图片', text: '笔记和图片' },
		twitch: { title: '聊天消息', text: '聊天消息' },
		kick: { title: '聊天消息', text: '聊天消息' },
		dribbble: { title: '作品', text: '作品' },
		whop: { title: '论坛帖子', text: '论坛帖子' },
		listmonk: { title: '邮件通讯', text: '邮件通讯' },
		pixelfed: { title: '照片和相册', text: '照片和相册' },
		peertube: { title: '视频', text: '视频' },
		lemmy: { title: '讨论、链接和图片', text: '讨论、链接和图片' },
		piefed: { title: '讨论、链接和图片', text: '讨论、链接和图片' }
	}
};

export default pages;
