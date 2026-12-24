import type en from '../en/pricing';

// Pricing page texts. Words in braces are filled in by the page (`{price}`, `{yearly}`,
// `{essentialsChannels}`, `{trial}`, `{count}`, `{total}`, `{cta}`, `{plan}` and the like): keep them as
// they are in every language. Prices arrive with their currency sign ("$19"), so never type a number
// or a sign next to one. Essentials, Team, Agency and product names stay in English.
const pricing: typeof en = {
	meta: {
		title: 'PostMovo 價格：{essentialsChannels} 個頻道每月 {price} 起',
		description:
			'Essentials 每月 {essentials}，包含 {essentialsChannels} 個頻道；Team 每月 {team}，包含 {teamChannels} 個；Agency 每月 {agency}，包含 {agencyChannels} 個。前 {trial} 天免費，年繳可省 {months} 個月。'
	},
	// One sentence other pages quote when they mention the price.
	line: '方案每月 {price} 起，年繳為每年 {yearly}，包含 {essentialsChannels} 個頻道。每個方案的前 {trial} 天都免費。',
	hero: {
		// The words in square brackets get the hand-drawn underline. Keep one bracketed part.
		title: '所有頻道，[一個固定價]',
		text: '選一個頻道數夠用的方案就好。所有平台、佇列和 AI 代理每個方案都有，前 {trial} 天免費。'
	},
	controls: {
		plans: '方案',
		channels: '{count} 個頻道',
		billing: '計費週期',
		monthly: '月繳',
		yearly: '年繳',
		save: '省 {months} 個月'
	},
	plans: {
		recommended: '推薦',
		perMonth: '/月',
		billedYearly: '年繳 {total}',
		billedMonthly: '按月計費',
		// Read by screen readers on each card's button: "Get started on the Team plan".
		ctaLabel: '{cta}，方案：{plan}',
		// Under the cards while plans are not on sale yet, and from the day they are.
		before:
			'付費方案即將開放。在那之前，新帳號可以免費使用 {free} 個頻道，還能試用 Team {trial} 天，不需要信用卡。',
		note: '註冊、連結頻道和撰寫貼文都免費，也不需要信用卡。第一則貼文要發出時，再選方案。',
		essentials: {
			name: 'Essentials',
			tagline: '適合一個人經營幾個頻道。',
			listLabel: '包含：',
			features: [
				'{essentialsChannels} 個頻道',
				'所有平台，包括 X',
				'排程貼文與串文無上限',
				'X 每月 {essentialsPosts} 則貼文',
				'點子無上限',
				'數據分析',
				'社群收件匣',
				'API、MCP 與 CLI，含 {essentialsKeys} 組 API 金鑰',
				'{essentialsStorage} 媒體空間',
				'1 位使用者'
			],
			cta: '開始使用'
		},
		team: {
			name: 'Team',
			tagline: '適合一起規劃、審核與發佈的團隊。',
			listLabel: 'Essentials 的所有功能，再加上：',
			features: [
				'{teamChannels} 個頻道',
				'團隊成員人數無上限',
				'存取權限等級',
				'內容審核',
				'多個工作區',
				'X 每月 {teamPosts} 則貼文',
				'{teamKeys} 組 API 金鑰，API 請求額度更高',
				'{teamStorage} 媒體空間'
			],
			cta: '開始使用'
		},
		agency: {
			name: 'Agency',
			tagline: '適合頻道很多的代理商與品牌。',
			listLabel: 'Team 的所有功能，再加上：',
			features: [
				'{agencyChannels} 個頻道',
				'X 每月 {agencyPosts} 則貼文',
				'{agencyKeys} 組 API 金鑰，API 請求額度最高',
				'{agencyStorage} 媒體空間'
			],
			cta: '開始使用'
		}
	},
	compare: {
		title: '比較各方案包含的功能',
		lede: '所有平台、AI 代理、API、收件匣和數據分析，每個方案都有。差別在於頻道、人數與工作區的數量。',
		feature: '功能',
		from: '每月 {price}',
		included: '包含',
		notIncluded: '不包含',
		values: {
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
					networks: '所有平台，包括 X',
					posts: '排程貼文與串文',
					xPosts: 'X 每月貼文數',
					calendar: '可拖放的行事曆',
					queue: '每個頻道專屬的佇列與發文時段',
					versions: '每個頻道各有一版貼文',
					firstComment: '首則留言排程',
					shortLinks: '可追蹤點擊的短網址',
					groups: '頻道群組',
					media: '媒體空間'
				}
			},
			community: {
				name: '社群',
				rows: {
					inbox: '在同一個收件匣回覆留言',
					xReplies: 'X 每月讀取回覆數',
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
					apiRequests: '每月 API 請求數（頻道全部連結時）',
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
					'註冊、連結頻道和撰寫貼文都不用錢。發佈在前 {trial} 天也免費；之後方案每月 {price} 起，包含 {essentialsChannels} 個頻道。'
				]
			},
			{
				question: '有免費試用嗎？',
				answer: [
					'有，每個方案的前 {trial} 天都免費。選方案時填寫信用卡，當天不會扣款，首次扣款前我們會寄信提醒。在那之前取消，就完全不用付費。'
				]
			},
			{
				question: '什麼算一個頻道？',
				answer: [
					'你發文的每個帳號都算一個：一個 YouTube 頻道、一個 TikTok 帳號、一個 Facebook 粉絲專頁。三個 YouTube 頻道就算三個。'
				]
			},
			{
				question: '我該選哪個方案？',
				answer: [
					'Essentials 適合一個人使用，最多 {essentialsChannels} 個頻道。Team 多了不限人數的團隊成員、存取權限等級、內容審核與多個工作區，包含 {teamChannels} 個頻道。Agency 功能相同，最多 {agencyChannels} 個頻道。'
				]
			},
			{
				question: '頻道不夠用怎麼辦？',
				answer: ['隨時可以在「設定」中換到更高的方案，只需補上剩餘週期的差額。']
			},
			{
				question: '之後可以更換頻道嗎？',
				answer: ['可以。隨時都能中斷一個，再連結另一個。只計算同時連結的頻道。']
			},
			{
				question: '貼文數量有限制嗎？',
				answer: [
					'只有 X 有限制，因為 X 對每則貼文收費。在 X 上，Essentials 每月 {essentialsPosts} 則，Team {teamPosts} 則，Agency {agencyPosts} 則，試用期間 {trialPosts} 則。X 對含連結的貼文收費更高，所以另外以加購包提供：{linkPrice} 可發 {linkPosts} 則。'
				]
			},
			{
				question: '包含 AI 代理嗎？',
				answer: [
					'包含，每個方案都有。MCP 伺服器、CLI 和 API 都不另外收費，Claude、ChatGPT 或任何代理都能幫你排程。'
				]
			},
			{
				question: '該選月繳還是年繳？',
				answer: ['都可以。年繳只收 {paid} 個月的費用就能用一整年，Essentials 每年 {yearly}。']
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
