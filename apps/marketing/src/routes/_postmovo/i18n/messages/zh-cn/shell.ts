import type en from '../en/shell';

// Texts every page shares: the header, the language menu, the footer and the closing band.
// `{price}` (a price with its currency sign), `{free}` and `{year}` are filled in by the page.
// Product, channel and agent names stay in English.
const shell: typeof en = {
	skipToContent: '跳到正文',
	// The button says the current language by its own name; this names the control for screen readers.
	language: '语言',
	nav: {
		home: 'PostMovo 首页',
		primary: '主导航',
		openMenu: '打开菜单',
		closeMenu: '关闭菜单',
		login: '登录',
		signup: '{price} 开始使用',
		pricing: '价格',
		menus: {
			features: '功能',
			integrations: '集成',
			resources: '资源'
		},
		features: {
			publish: {
				title: '发布',
				text: '在可拖放的日历上规划和排期帖子'
			},
			create: {
				title: '创作',
				text: '把灵感收进看板，再变成帖子'
			},
			community: {
				title: '互动',
				text: '在一个收件箱里回复各渠道的评论'
			},
			insights: {
				title: '洞察',
				text: '看清哪些帖子和渠道表现最好'
			},
			collaborate: {
				title: '协作',
				text: '邀请团队加入，帖子发出前先审批'
			},
			agents: {
				title: 'AI 智能体',
				text: '让 Claude、ChatGPT 或 Cursor 替你排期'
			},
			mcp: {
				title: 'MCP 服务器',
				text: '一个 URL，连接任何 MCP 客户端'
			}
		},
		allFeatures: '查看所有功能',
		integrations: {
			channels: '渠道',
			allChannels: '查看全部渠道',
			agents: 'AI 智能体',
			allAgents: '查看全部 AI 智能体',
			developers: '开发者'
		},
		resources: {
			blog: {
				title: '博客',
				text: '关于排期、AI 智能体和增长的指南'
			},
			news: {
				title: '最新动态',
				text: '新渠道和新功能的上线消息'
			},
			docs: {
				title: '开发者文档',
				text: '把 PostMovo 接入你的智能体、脚本和应用'
			},
			mcpSetup: {
				title: 'MCP 配置',
				text: '各个 AI 客户端的分步配置指南'
			},
			support: {
				title: '支持',
				text: '账号、账单和新渠道需求'
			}
		}
	},
	footer: {
		ready: {
			title: '准备好开始了吗？',
			// Each entry is one line.
			lines: ['用 PostMovo 扩大你在社交媒体上的影响力。', '定时发布、分析数据、与受众互动。']
		},
		tagline: '为创始人和小团队打造的社交媒体排期工具，AI 智能体也能直接操作。',
		columns: {
			features: '功能',
			channels: '渠道',
			agents: 'AI 智能体',
			resources: '资源',
			company: '公司'
		},
		links: {
			blog: '博客',
			news: '最新动态',
			docs: '文档',
			n8n: 'n8n 节点',
			sdk: 'TypeScript SDK',
			pricing: '价格',
			contact: '联系我们',
			terms: '服务条款',
			privacy: '隐私政策',
			refunds: '退款',
			dataDeletion: '数据删除'
		},
		rights: '© {year} PostMovo。保留所有权利。'
	},
	cta: {
		title: '准备好开始了吗？',
		text: '几分钟就能连接渠道、排好第一条帖子。最多 {free} 个渠道免费。',
		button: '{price} 开始使用'
	}
};

export default shell;
