import type en from '../en/home';

// Home page texts. `{count}`, `{trial}`, `{channels}`, `{mcpUrl}` and `{pricing}` are filled in by
// the page; keep them as they are.
const home: typeof en = {
	meta: {
		title: '社群排程工具：貼文排程與社群行事曆，{trial} 天免費 - PostMovo',
		description:
			'用一個行事曆把貼文和影片排程到 {count} 個社群平台，可以自己動手，也可以透過 ChatGPT 和 Claude。前 {trial} 天免費。'
	},
	hero: {
		title: '[在一個地方]排程、發佈所有社群貼文',
		sub: '貼文寫一次，排進 {count} 個社群平台，回覆留言，看出什麼有效。可以自己來，也可以交給 ChatGPT 或 Claude。',
		cta: '免費開始使用',
		note: '前 {trial} 天免費',
		channelsLabel: '支援的頻道'
	},
	film: {
		watch: '觀看影片',
		title: '{seconds} 秒看懂 PostMovo',
		description:
			'一支沒有旁白的短片：貼文寫一次，為每個平台調整，在一個日曆上發往所有平台；讓 AI 助理安排影片、回覆留言，在手機上也能操作；看出什麼有效，還能部署在自己的伺服器上。'
	},
	core: {
		heading: '核心功能',
		learnMore: '了解更多',
		publish: {
			label: '發佈',
			title: '規劃一整週，準時發佈',
			text: '所有貼文都在同一個行事曆上。為每個頻道設定專屬的佇列與發文時段，PostMovo 會準時發佈。'
		},
		create: {
			label: '創作',
			title: '留住每個點子，把最好的變成貼文',
			text: '靈感一來就存下來、加上標籤，準備好了再變成貼文。'
		},
		community: {
			label: '互動',
			title: '在一個地方回覆留言',
			text: '在同一份清單裡閱讀並回覆各頻道的留言，每週都會被問到的問題，用常用回覆就能搞定。'
		},
		insights: {
			label: '數據分析',
			title: '看出什麼有效',
			text: '掌握頻道與貼文的表現，找出有效的內容，需要時還能匯出報告。'
		}
	},
	more: {
		heading: '還有更多',
		collaborate: {
			title: '協作',
			text: '把團隊帶進同一個工作區並分配角色，貼文可以先等審核通過再發佈。'
		},
		agents: {
			title: 'AI 助理',
			text: '連結 ChatGPT、Claude、Cursor 等 AI 助理，讓它們在你的工作區裡起草並排程貼文。'
		},
		api: {
			title: 'API 與自動化',
			text: 'REST API、webhook、TypeScript SDK、CLI 和 n8n 節點，想自動化的都做得到。'
		}
	},
	channels: {
		title: '連結你的頻道'
	},
	assistant: {
		eyebrow: 'MCP · API · AI 代理',
		title: '直接在 [AI 助理]裡規劃與發文',
		text: '把 PostMovo 連結到 ChatGPT 或 Claude，用對話就能處理發文。連結時由你決定開放一個工作區或全部工作區。',
		askLabel: '詢問：',
		ask: '「這個月表現最好的貼文是哪些？」你的助理會從 PostMovo 讀取數據。',
		planLabel: '規劃：',
		plan: '把有效的內容變成下週的貼文。',
		postLabel: '發佈：',
		post: '貼文會進入你的佇列，在你設定的時間發出。',
		learnMore: '了解更多',
		docs: '閱讀文件',
		chatPrompt: '把這週的三支 Shorts 排到 YouTube、TikTok 和 Instagram，每天一支，晚上 6 點發佈。',
		chatReply:
			'完成。我找到了你的三支影片，為每個平台各寫了一段說明文字，並排在週一、週三、週五晚上 6:00 發佈。YouTube 的請在 PostMovo 裡核准一下。',
		chatDone: '已在 PostMovo 排程',
		chatApp: {
			using: '正在使用 PostMovo',
			newChat: '新聊天',
			search: '搜尋聊天',
			library: '資料庫',
			ask: '想問什麼都可以'
		}
	},
	youtube: {
		title: '每支 YouTube 影片和每則回覆都由你核准',
		text: 'PostMovo 使用 YouTube API Services 發佈你的影片，並顯示影片的留言和數據。你核准之前，什麼都不會傳到 YouTube。',
		approve: {
			title: '每支影片你都先看過',
			text: '你登入 PostMovo，檢查影片、標題和設定，再自己排程或發佈。留言的每則回覆也由你自己送出。'
		},
		assistants: {
			title: 'AI 助理和應用程式要先問你',
			text: 'ChatGPT、Claude、API、CLI 或 n8n 為 YouTube 排程的內容，都要等你在 PostMovo 裡核准才會發出。影片、文字或設定有變更時，會再請你核准一次。'
		},
		data: {
			title: '誰能看你的資料由你決定',
			text: '只有你允許連結的助理或應用程式，才能在你選定的工作區裡看到你的 YouTube 頻道、留言和數據。你隨時可以取消它的權限。'
		},
		privacy: '閱讀隱私權政策',
		docs: '了解核准流程'
	},
	resources: {
		eyebrow: '資源',
		title: '學習、開發、取得協助',
		text: '把貼文發得更好的指南、在 PostMovo 上開發用的文件，還有需要時找得到的協助。'
	},
	facts: {
		eyebrow: '沒有意外',
		title: '數字先講清楚',
		text: '註冊之前，先看 PostMovo 涵蓋什麼、要花多少錢。',
		button: '查看價格',
		networks: '個可發佈的社群平台',
		assistants: '款可連結的 AI 助理與代理',
		trial: '天免費試用',
		price: '每月，包含 {essentialsChannels} 個頻道；年繳為每年 {yearly}'
	},
	cta: {
		title: '讓社群貼文[按時發出]',
		note: '前 {trial} 天免費，註冊不需要信用卡。'
	},
	faq: {
		title: '常見問題',
		items: [
			{
				question: 'PostMovo 是什麼？',
				answer: [
					'PostMovo 是一款社群媒體排程工具。貼文寫一次、選好頻道，它就會按排程發佈到每個頻道，留言和成效也會回到同一個地方。',
					'你也可以讓 ChatGPT 或 Claude 這類 AI 助理幫你規劃、撰寫並排程貼文。所有內容都會出現在同一個行事曆上。'
				]
			},
			{
				question: 'PostMovo 支援哪些社群平台？',
				answer: [
					'PostMovo 可以發佈到 {channels}。',
					'其中 {live} 個現在就能連結，包括 YouTube、Discord、Bluesky、Mastodon、Tumblr 和 WordPress。其他平台會在核准我們的應用程式後陸續開放。'
				]
			},
			{
				question: '可以把同一則內容一次發到多個平台嗎？',
				answer: [
					'可以。貼文寫一次、選好頻道，PostMovo 會為每個頻道準備各自的版本，發佈前你可以依平台調整說明文字、媒體或設定。'
				]
			},
			{
				question: 'ChatGPT 或 Claude 這類 AI 助理可以透過 PostMovo 發文嗎？',
				answer: [
					'可以。把一個 MCP URL（{mcpUrl}）加到你的助理裡，登入 PostMovo，再允許它使用一個工作區或全部工作區。之後助理就能列出你的頻道、起草貼文、排程發佈，並回報成效。',
					'YouTube 的每支影片和每則留言回覆，都要等你在 PostMovo 裡核准才會發出。'
				]
			},
			{
				question: 'PostMovo 有 API 和 webhook 嗎？',
				answer: [
					'有。每個帳號都包含可管理貼文、媒體與頻道的 REST API、貼文與頻道事件的 webhook、TypeScript SDK、CLI 和 n8n 節點。',
					'透過 API 發往 YouTube 的影片和回覆，也要等你在 PostMovo 裡核准才會發出。'
				]
			},
			{
				question: 'PostMovo 提供哪些分析數據？',
				answer: [
					'「數據分析」會顯示每則貼文與每個頻道的觀看次數、互動、追蹤者人數等數據，資料來自各平台的官方 API。你可以匯出 PDF 報告，或把摘要當成貼文分享出去。'
				]
			},
			{
				question: '可以和團隊一起使用嗎？',
				answer: [
					'可以。Team 和 Agency 方案提供不限人數的團隊成員、存取權限等級與內容審核，貼文可以先經過審閱再發佈。'
				]
			},
			{
				question: 'PostMovo 要多少錢？',
				answer: ['{pricing}']
			}
		]
	}
};

export default home;
