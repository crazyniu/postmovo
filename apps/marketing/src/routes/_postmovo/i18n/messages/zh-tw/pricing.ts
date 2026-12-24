import type en from '../en/pricing';

// Pricing page texts. Words in braces are filled in by the page (`{free}`, `{price}`, `{total}`,
// `{essentials}`, `{team}`, `{count}`, `{months}`, `{paid}`, `{first}`, `{posts}`, `{trial}`,
// `{cta}`, `{plan}`): keep them as they are. Prices arrive with their currency sign ("$5"), so
// never type a number or a sign next to one. Essentials, Team and product names stay in English;
// the Free plan is 免費 (免費方案 in a sentence).
const pricing: typeof en = {
	meta: {
		title: 'PostMovo 價格：{free} 個頻道免費，之後每個頻道每月 {price}',
		description:
			'PostMovo 最多 {free} 個頻道免費。之後 Essentials 每個頻道每月 {essentials}，Team 每個頻道每月 {team}；年繳可省 {months} 個月。'
	},
	// One sentence other pages quote when they mention the price.
	line: 'PostMovo 最多 {free} 個頻道免費。付費方案每個頻道每月 {price} 起，年繳則為 {yearly} 起。',
	hero: {
		// The words in square brackets get the hand-drawn underline. Keep one bracketed part.
		title: '跟著頻道數走的[價格]',
		text: '最多 {free} 個頻道可以免費使用。超過之後依連結的頻道數付費，而且每多一個頻道都更便宜。'
	},
	controls: {
		plans: '方案',
		channelCount: '頻道數量',
		fewer: '減少頻道',
		more: '增加頻道',
		oneChannel: '1 個頻道',
		channels: '{count} 個頻道',
		billing: '計費週期',
		monthly: '月繳',
		yearly: '年繳',
		save: '省 {months} 個月'
	},
	plans: {
		recommended: '推薦',
		freeSub: '最多 {free} 個頻道',
		perMonth: '/月',
		billedYearly: '年繳 {total}',
		billedMonthly: '按月計費',
		// Read by screen readers on each card's button: "開始使用，方案：Team". The plan name comes
		// last so no space is left hanging after a Chinese plan name.
		ctaLabel: '{cta}，方案：{plan}',
		note: '每個帳號都從免費方案開始。Team 可免費試用 {trial} 天，不需要信用卡。需要更多頻道或想邀請團隊加入時，在應用程式內升級即可。',
		free: {
			name: '免費',
			tagline: '適合剛起步、想把在意的頻道都試一遍的你。',
			listLabel: '包含：',
			features: [
				'最多 {free} 個頻道，不含 X',
				'行事曆與佇列排程',
				'每個頻道 {posts} 則排程貼文',
				'1 則排程串文',
				'{ideas} 個點子，以及標籤與範本',
				'社群收件匣',
				'數據分析',
				'透過 MCP 使用 AI 代理',
				'REST API、CLI 與 SDK，含 1 組 API 金鑰',
				'1 位使用者'
			],
			cta: '免費開始使用'
		},
		essentials: {
			name: 'Essentials',
			tagline: '適合要發佈到更多頻道的創作者與企業。',
			listLabel: '免費方案的所有功能，再加上：',
			features: [
				'付費幾個頻道，就能連結幾個',
				'X 頻道',
				'排程貼文、串文與點子無上限',
				'頻道群組',
				'1 位使用者',
				'{essentialsKeys} 個 API 金鑰，API 請求額度更高'
			],
			cta: '開始使用'
		},
		team: {
			name: 'Team',
			tagline: '適合一起規劃、審核與發佈的團隊和代理商。',
			listLabel: 'Essentials 的所有功能，再加上：',
			features: [
				'團隊成員人數無上限',
				'存取權限等級',
				'內容審核',
				'多個工作區',
				'{teamKeys} 個 API 金鑰，API 請求額度最高'
			],
			cta: '開始使用'
		}
	},
	volume: {
		title: '每多一個頻道都更便宜',
		text: '前幾個頻道以原價計費。超過 {first} 個頻道後，每多加一個都更便宜，所以頻道越多，平均每個頻道的價格就越低。表中費率是月繳時每個頻道每月的價格；年繳可省下 {months} 個月的費用。',
		channels: '頻道',
		each: '每個 {price}'
	},
	compare: {
		title: '比較各方案包含的功能',
		lede: 'AI 代理、API、收件匣和數據分析，每個方案都有。付費方案多了更多頻道、進階發佈功能與團隊協作。',
		feature: '功能',
		from: '每個頻道每月 {price}',
		included: '包含',
		notIncluded: '不包含',
		values: {
			upTo: '最多 {free} 個',
			perChannel: '依頻道計費',
			unlimited: '無上限',
			several: '多個'
		},
		groups: {
			create: {
				name: '創作',
				rows: {
					ideas: '點子看板',
					tags: '標籤',
					templates: '貼文範本',
					drafts: '草稿'
				}
			},
			publish: {
				name: '發佈',
				rows: {
					channels: '頻道',
					xChannels: 'X 頻道',
					posts: '每個頻道的排程貼文數',
					threads: '排程串文數',
					calendar: '可拖放的行事曆',
					queue: '每個頻道專屬的佇列與發文時段',
					versions: '每個頻道各有一版貼文',
					firstComment: '首則留言排程',
					shortLinks: '可追蹤點擊的短網址',
					groups: '頻道群組',
					media: '媒體庫'
				}
			},
			community: {
				name: '社群',
				rows: {
					inbox: '在同一個收件匣回覆留言',
					savedReplies: '常用回覆',
					score: '留言分數'
				}
			},
			insights: {
				name: '數據分析',
				rows: {
					insights: '頻道與貼文數據分析',
					reports: 'PDF 與 Markdown 報告',
					goal: '發文目標與連續紀錄'
				}
			},
			collaborate: {
				name: '協作',
				rows: {
					users: '使用者',
					access: '存取權限等級',
					approval: '內容審核',
					workspaces: '工作區'
				}
			},
			agents: {
				name: 'AI 代理與開發者',
				rows: {
					mcp: '支援 Claude、ChatGPT、Cursor 等的 MCP 伺服器',
					api: 'REST API 與 TypeScript SDK',
					apiKeys: '每人的 API 金鑰數',
					apiRequests: '每個頻道每月的 API 請求數（最多以 10 個頻道累計）',
					cli: 'CLI 與 n8n 節點',
					webhooks: 'Webhook'
				}
			},
			support: {
				name: '支援',
				rows: {
					email: '電子郵件支援'
				}
			}
		}
	},
	faq: {
		title: '常見問題',
		items: [
			{
				question: 'PostMovo 是免費的嗎？',
				answer: [
					'是的。免費方案可以連結最多 {free} 個頻道並排程貼文，完全不用付費。付費方案每個頻道每月 {price} 起，年繳則為 {yearly} 起。'
				]
			},
			{
				question: '有免費試用嗎？',
				answer: [
					'有。每個帳號都能在應用程式內啟用一次 {trial} 天的 Team 方案試用，不需要信用卡。試用結束後會回到免費方案：頻道仍保持連結，但超過前 {free} 個的頻道會被鎖定，升級後才能解鎖。'
				]
			},
			{
				question: '什麼算一個頻道？',
				answer: [
					'你發文的每個帳號都算一個：一個 YouTube 頻道、一個 TikTok 帳號、一個 Facebook 粉絲專頁。三個 YouTube 頻道就算三個。'
				]
			},
			{
				question: '頻道變多時，價格怎麼算？',
				answer: [
					'前 {first} 個頻道以原價計費，之後每個頻道都更便宜。本頁的表格列出了各級距頻道數的費率。'
				]
			},
			{
				question: '該選月繳還是年繳？',
				answer: [
					'都可以。年繳只收 {paid} 個月的費用就能用一整年：Essentials 每個頻道換算下來每月 {yearly}，月繳則是 {price}。'
				]
			},
			{
				question: 'Essentials 和 Team 有什麼不同？',
				answer: [
					'Essentials 適合一個人使用。Team 多了不限人數的團隊成員、存取權限等級、內容審核與多個工作區。'
				]
			},
			{
				question: '之後可以增加或移除頻道嗎？',
				answer: ['可以。你隨時都能增減方案的頻道數，價格會跟著調整。']
			},
			{
				question: '包含 AI 代理嗎？',
				answer: [
					'包含，每個方案都有，免費方案也不例外。MCP 伺服器、CLI 和 API 都不另外收費，Claude、ChatGPT 或任何代理都能幫你排程。'
				]
			},
			{
				question: '銷售稅和 VAT 由誰處理？',
				answer: ['付款由我們的經銷商處理，銷售稅和 VAT 也由他們負責。你可以隨時在「設定」中取消。']
			},
			{
				question: '可以退款嗎？',
				answer: ['可以。下方的退款政策說明了適用情況與辦理方式。']
			}
		]
	},
	refund: '閱讀退款政策'
};

export default pricing;
