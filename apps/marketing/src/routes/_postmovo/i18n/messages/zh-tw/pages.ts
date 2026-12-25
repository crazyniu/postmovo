import type en from '../en/pages';

// Browser-tab and search-result texts of the feature and channel pages, and the words for what
// each channel publishes. `{count}` (how many networks), `{name}` (a channel's name), `{trial}`
// (how many days are free), `{formats}` (from `formats.*.title`) and `{formatsText}` (from
// `formats.*.text`) are filled in by the page; keep them as they are. Channel and product names
// stay in English.
const pages: typeof en = {
	// The first step of a breadcrumb trail.
	home: '首頁',
	features: {
		publish: {
			title: '社群媒體行事曆與貼文排程工具 - PostMovo',
			description:
				'在可拖放的行事曆上規劃一整週的貼文，為每個頻道設定專屬的佇列與發文時段，在同一個地方發佈到所有平台。'
		},
		create: {
			title: '社群媒體內容點子看板 - PostMovo',
			description:
				'把貼文點子存到看板上、加上標籤、重複使用範本，準備好了再把最好的點子變成每個頻道各自的版本。'
		},
		community: {
			title: '社群媒體留言收件匣 - PostMovo',
			description:
				'在同一個收件匣閱讀並回覆各頻道的留言，每週都會被問到的問題用常用回覆處理，不讓任何提問等上好幾天。'
		},
		insights: {
			title: '社群媒體數據分析與報告 - PostMovo',
			description:
				'查看各頻道的觀看次數、互動、追蹤者與觀看時間，排序貼文找出有效的內容，並匯出 PDF 或 Markdown 報告。'
		},
		collaborate: {
			title: '社群媒體團隊協作與審核 - PostMovo',
			description:
				'邀請團隊加入，決定誰撰寫、誰審核，在同一個共用工作區裡，每則貼文發佈前都先審核。'
		}
	},
	featuresIndex: {
		title: '社群媒體管理工具：所有功能 - PostMovo',
		description:
			'PostMovo 的所有功能：內容行事曆、點子看板、留言收件匣、數據分析與報告、審核流程、AI 代理和 API。'
	},
	// The page that lists every channel.
	channels: {
		title: '一次發文到所有社群平台：支援 {count} 個平台 - PostMovo',
		description:
			'貼文寫一次，依平台調整內容，一次排程到 YouTube、TikTok、Bluesky、Mastodon、Discord、Telegram 等社群平台。'
	},
	// The page about the MCP server.
	mcp: {
		title: '給 AI 代理的社群媒體 MCP 伺服器 - PostMovo',
		description:
			'透過 PostMovo 的 MCP 伺服器，Claude、ChatGPT、Cursor、Codex 和任何 MCP 用戶端都能排程和發佈貼文。貼上一個網址並登入即可，不用 API 金鑰。'
	},
	// One channel's page. A channel with Insights uses `descriptionWithInsights`.
	channel: {
		title: '{name} 排程工具：{formats} - PostMovo',
		titleShort: '{name} 排程工具，{trial} 天免費 - PostMovo',
		description: '用一個行事曆排程 {name} {formatsText}，並讓 AI 代理幫你起草。前 {trial} 天免費。',
		descriptionWithInsights:
			'用一個行事曆排程 {name} {formatsText}，讓 AI 代理幫你起草，再到「數據分析」看出什麼有效。前 {trial} 天免費。'
	},
	// What each channel publishes, in the words each network uses in Taiwan. `title` stands alone
	// as a label or ends a heading; `text` sits inside a sentence. In Chinese the two are the same.
	// Every entry starts with a CJK word, so sentences may put it right after CJK text.
	formats: {
		facebook: { title: '貼文、Reels 與限時動態', text: '貼文、Reels 與限時動態' },
		instagram: {
			title: '貼文、Reels、輪播與限時動態',
			text: '貼文、Reels、輪播與限時動態'
		},
		threads: { title: '貼文、串文與輪播', text: '貼文、串文與輪播' },
		linkedin: { title: '貼文、文件與投票', text: '貼文、文件與投票' },
		bluesky: { title: '貼文、串文與影片', text: '貼文、串文與影片' },
		x: { title: '貼文、串文與票選活動', text: '貼文、串文與票選活動' },
		tiktok: { title: '影片與照片輪播', text: '影片與照片輪播' },
		youtube: { title: '影片與 Shorts', text: '影片與 Shorts' },
		googlebusiness: { title: '最新動態、優惠與活動', text: '最新動態、優惠與活動' },
		pinterest: { title: '釘圖與影片釘圖', text: '釘圖與影片釘圖' },
		mastodon: { title: '貼文與串文', text: '貼文與串文' },
		discord: { title: '頻道公告', text: '頻道公告' },
		telegram: { title: '頻道貼文', text: '頻道貼文' },
		slack: { title: '頻道訊息', text: '頻道訊息' },
		tumblr: { title: '文字、照片與影片', text: '文字、照片與影片' },
		wordpress: { title: '部落格文章', text: '部落格文章' },
		devto: { title: '文章', text: '文章' },
		nostr: { title: '筆記與照片', text: '筆記與照片' },
		twitch: { title: '聊天訊息', text: '聊天訊息' },
		kick: { title: '聊天訊息', text: '聊天訊息' },
		dribbble: { title: '作品', text: '作品' },
		whop: { title: '論壇貼文', text: '論壇貼文' },
		listmonk: { title: '電子報', text: '電子報' },
		pixelfed: { title: '照片與相簿', text: '照片與相簿' },
		peertube: { title: '影片', text: '影片' },
		lemmy: { title: '討論、連結與圖片', text: '討論、連結與圖片' },
		piefed: { title: '討論、連結與圖片', text: '討論、連結與圖片' }
	}
};

export default pages;
