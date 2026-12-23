import type en from '../en/shell';

// Texts every page shares: the header, the language menu, the footer and the closing band.
// `{price}` (a price with its currency sign), `{free}` and `{year}` are filled in by the page:
// keep them as they are. Product, channel and agent names stay in English.
const shell: typeof en = {
	skipToContent: '跳至主要內容',
	// The button says the current language by its own name; this names the control for screen readers.
	language: '語言',
	nav: {
		home: 'PostMovo 首頁',
		primary: '主要導覽',
		openMenu: '開啟選單',
		closeMenu: '關閉選單',
		login: '登入',
		signup: '{price} 開始使用',
		pricing: '價格',
		menus: {
			features: '功能',
			integrations: '整合',
			resources: '資源'
		},
		features: {
			publish: {
				title: '發佈',
				text: '在可拖放的行事曆上規劃並排程貼文'
			},
			create: {
				title: '創作',
				text: '在看板上收集點子，再變成貼文'
			},
			community: {
				title: '社群',
				text: '在同一個收件匣回覆各頻道的留言'
			},
			insights: {
				title: '數據分析',
				text: '看出哪些貼文和頻道表現最好'
			},
			collaborate: {
				title: '協作',
				text: '邀請團隊加入，貼文發佈前先審核'
			},
			agents: {
				title: 'AI 代理',
				text: '讓 Claude、ChatGPT 或 Cursor 幫你排程'
			},
			mcp: {
				title: 'MCP 伺服器',
				text: '一個 URL，連結任何 MCP 用戶端'
			}
		},
		allFeatures: '查看所有功能',
		integrations: {
			channels: '頻道',
			allChannels: '查看所有頻道',
			agents: 'AI 代理',
			allAgents: '查看所有 AI 代理',
			developers: '開發者'
		},
		resources: {
			blog: {
				title: '部落格',
				text: '排程、AI 代理與成長的實用指南'
			},
			news: {
				title: '最新消息',
				text: '新頻道與新功能，上線就告訴你'
			},
			docs: {
				title: '開發者文件',
				text: '把 PostMovo 接上你的代理、腳本與應用程式'
			},
			mcpSetup: {
				title: 'MCP 設定',
				text: '各種 AI 用戶端的逐步設定指南'
			},
			support: {
				title: '支援',
				text: '帳號、帳單與頻道相關需求'
			}
		}
	},
	footer: {
		ready: {
			title: '準備好開始了嗎？',
			// Each entry is one line.
			lines: ['用 PostMovo 壯大你的社群媒體影響力。', '排程、分析，並與你的受眾互動。']
		},
		tagline: '為創業者與小型團隊打造、AI 代理也能操作的社群媒體排程工具。',
		columns: {
			features: '功能',
			channels: '頻道',
			agents: 'AI 代理',
			resources: '資源',
			company: '公司'
		},
		links: {
			blog: '部落格',
			news: '最新消息',
			docs: '文件',
			n8n: 'n8n 節點',
			sdk: 'TypeScript SDK',
			pricing: '價格',
			contact: '聯絡我們',
			terms: '服務條款',
			privacy: '隱私權政策',
			refunds: '退款',
			dataDeletion: '資料刪除'
		},
		rights: '© {year} PostMovo 版權所有。'
	},
	cta: {
		title: '準備好開始了嗎？',
		text: '連結你的頻道，幾分鐘內就能排好第一則貼文。最多 {free} 個頻道免費。',
		button: '{price} 開始使用'
	}
};

export default shell;
