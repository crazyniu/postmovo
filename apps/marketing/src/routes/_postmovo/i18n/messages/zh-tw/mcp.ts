import type { McpMessages } from '../en/mcp';

// The page at `/mcp`. What the braces and square brackets mean is written in `../en/mcp.ts`.
const mcp: McpMessages = {
	hero: {
		label: 'PostMovo MCP 伺服器',
		title: '給 AI 代理使用的社群媒體 MCP 伺服器',
		bullets: [
			'支援 Claude、ChatGPT、Cursor、Codex 和任何 MCP 用戶端',
			'開口說一聲，就能排程並發佈到 {count} 個平台',
			'一段提示詞，加上一次瀏覽器登入，不需要 API 金鑰'
		],
		cta: '開始使用',
		docs: '閱讀文件',
		note: 'PostMovo MCP 讓 AI 代理透過 Model Context Protocol 使用你的 PostMovo 帳號。請務必隨時有人參與把關。查看每一篇 [AI 代理指南]。'
	},
	what: {
		title: '什麼是社群媒體 MCP 伺服器？',
		text: '社群媒體 MCP 伺服器讓 AI 助理替你發文。PostMovo 的伺服器把你的頻道、貼文、媒體、留言和數據變成工具，Claude、ChatGPT 或 Cursor 就能依你的要求撰寫草稿、排程和發佈。',
		ask: {
			title: '用平常的話說就好',
			text: '告訴 AI 要發什麼、什麼時候發。它會幫你寫好、排程並發佈。'
		},
		networks: {
			title: '一次發到 {count} 個平台',
			text: '在一段對話裡發佈到 YouTube、TikTok、Instagram、LinkedIn、X 等平台。'
		},
		connect: {
			title: '一段提示詞，連結一次',
			text: '不用安裝。把一段提示詞交給 ChatGPT、Claude、Cursor 或 Codex，再登入就好。'
		},
		schedule: {
			title: '提前排程',
			text: '請 AI 規劃一週的內容並選好時間，PostMovo 會準時發佈。'
		},
		results: {
			title: '數據和留言',
			text: 'AI 可以讀取貼文數據和收件匣裡的留言，並回覆留言。'
		},
		account: {
			title: '始終在你的帳號裡',
			text: '連結時用你自己的 PostMovo 帳號登入，可以只開放一個工作區，也可以全部開放。'
		}
	},
	tools: {
		title: 'PostMovo MCP 能做什麼？',
		text: '這些是你的 AI 能用的工具。唯讀權限用來查看內容；完整權限還包含會更動貼文或送到平台的工具。',
		tool: '工具',
		does: '用途',
		readOnly: '唯讀',
		full: '完整權限',
		yes: '是',
		no: '否',
		reference: '完整說明請見[工具參考]。',
		list: {
			list_workspaces: '列出你可以使用的工作區',
			list_accounts: '列出你已連結的頻道',
			list_posts: '依狀態或日期尋找貼文',
			get_post: '讀取一則貼文和它的各個版本',
			validate_post: '依每個平台的規則檢查貼文',
			suggest_next_slot: '尋找下一個空檔時段',
			get_post_metrics: '讀取貼文的數據',
			list_inbox: '讀取收件匣裡的留言',
			create_post: '儲存一份新草稿',
			set_post_variants: '為每個頻道寫一個版本',
			upload_media_from_url: '透過連結加入媒體',
			add_post_to_queue: '把貼文加入頻道的佇列',
			schedule_post: '把貼文排到指定時間',
			publish_post_now: '立即發佈貼文',
			retry_failed_variants: '重試被平台拒絕的版本',
			reply_to_comment: '回覆留言',
			pause_channel_queue: '暫停頻道的佇列'
		}
	},
	connect: {
		title: '如何把 AI 代理連結到 PostMovo MCP 伺服器？',
		text: '貼上一段提示詞，登入，然後直接提出要求。只要幾分鐘。',
		promptTitle: '把這段提示詞交給你的代理',
		promptText: '每個代理都用同一段提示詞，裡面沒有任何機密。',
		promptLabel: '設定提示詞',
		linkText: '你的用戶端只要求填寫網址？貼上這個連結。',
		linkLabel: 'PostMovo MCP 連結',
		signInTitle: '登入並允許存取',
		signInText:
			'用戶端會在瀏覽器開啟 PostMovo 登入頁。選擇工作區，點「允許存取」，然後說「列出我已連結的頻道」，確認連結成功。',
		points: ['不用複製 API 金鑰', '開放一個工作區或全部', '隨時可以在 PostMovo 撤銷'],
		steps: [
			'複製設定提示詞。',
			'貼到你的代理裡。它會加入伺服器，或告訴你該點哪裡。',
			'用戶端提示時登入 PostMovo，並允許存取。',
			'請代理發文。先從草稿開始。'
		],
		setUp: '設定 {name}',
		taglines: {
			claude: '在網頁、桌面或手機上告訴 Claude，請它規劃和排程貼文。',
			chatgpt: '在 ChatGPT 對話裡撰寫草稿、排程和發佈。',
			cursor: '在哪個編輯器上線，就在哪個編輯器宣布。'
		}
	},
	clients: {
		title: '各用戶端的安裝方式',
		text: '大多數用戶端用同一個連結。每篇指南都有具體步驟，以及連不上時該怎麼辦。',
		client: '用戶端',
		where: '在哪裡加入',
		setup: '設定',
		guide: '{name} 指南',
		guidesTitle: '各代理的設定指南',
		surfaces: {
			chatgpt: 'ChatGPT 中的自訂連接器',
			claude: '網頁、桌面和手機通用的自訂連接器',
			codex: 'config.toml 中的遠端 MCP',
			'claude-code': '一行終端機指令',
			cursor: 'Cursor 中的 mcp.json',
			'gemini-cli': 'Gemini CLI 中的 settings.json',
			'github-copilot': 'VS Code 中的 MCP 伺服器',
			'vs-code': 'MCP: Add Server',
			grok: '自訂連接器或 Grok Build CLI',
			'grok-bot': 'HTTP API 技能',
			openclaw: 'openclaw mcp',
			hermes: 'OAuth MCP 伺服器',
			opencode: 'opencode.json',
			perplexity: '遠端連接器',
			devin: 'MCP Marketplace',
			antigravity: '本機橋接'
		}
	},
	cli: {
		title: '你的代理不支援 MCP？',
		text: '只要能執行 shell 指令，就能使用 PostMovo CLI。每個指令都能輸出 JSON，代理可以直接讀取結果，不用猜。機器人和你自己的應用程式可以使用 API。',
		cliDocs: 'CLI 文件',
		apiDocs: 'API 文件',
		agents: '所有 AI 代理'
	},
	orbit: {
		title: '一個 MCP 連結，管好你所有的頻道',
		text: '在 PostMovo 連結一次帳號，任何 MCP 用戶端就都能發文到這些帳號，PostMovo 會在你設定的時間發佈。'
	},
	security: {
		title: 'PostMovo MCP 伺服器安全嗎？',
		text: 'AI 只在你的 PostMovo 帳號裡工作，權限由你核准。',
		oauth: {
			title: 'OAuth 登入，不需要 API 金鑰',
			text: '用戶端會在瀏覽器開啟 PostMovo 登入頁。不用把金鑰或密碼貼到對話裡。'
		},
		access: {
			title: '唯讀或完整權限',
			text: '用戶端要求 mcp:read 可查看排程和數據，要求 mcp:full 可建立、排程和發佈。登入頁會寫明是哪一種。'
		},
		channels: {
			title: '只限你已連結的頻道',
			text: 'AI 只能使用你在 PostMovo 工作區裡連結的頻道，並遵守每個平台的規則。'
		},
		revoke: {
			title: '隨時撤銷',
			text: '你可以隨時在 PostMovo 取消用戶端的權限。草稿會留在行事曆上，等你檢查。'
		}
	},
	chats: {
		title: '你可以請 AI 做什麼？',
		text: '你會交給社群同事做的事，都可以交給它。以下是範例對話。',
		claude: {
			prompt: '列出我已連結的頻道，然後為每個頻道寫一則介紹新功能的貼文草稿。',
			reply: '你已連結 YouTube、TikTok 和 Instagram。我存了三份草稿，每個頻道一份，請你檢查。',
			done: '已在 PostMovo 存為草稿'
		},
		chatgpt: {
			prompt: '把這週的三支影片排到 YouTube，每天上午 10 點一支。',
			reply: '完成。週一、週二和週三上午 10:00 已排到 YouTube。請在 PostMovo 核准這些影片。',
			done: '已在 PostMovo 排程'
		},
		cursor: {
			prompt: '上週哪則貼文的觀看次數最多？回覆一下它的新留言。',
			reply: '觀看次數最多的是你的發表影片。有兩則新留言詢問價格，我已經回覆了。',
			done: '已在 PostMovo 回覆'
		}
	},
	platforms: {
		title: '我的 AI 可以發文到哪些平台？',
		text: 'PostMovo 支援的所有平台，共 {count} 個。',
		availableNow: '（現已開放）',
		open: '其中 {live} 個現已開放；其他平台核准我們的應用程式後就會開放。',
		youtube: '在 YouTube 上，每支影片和每則留言回覆都要等你在 PostMovo 核准後才會發出。',
		approval: '了解核准流程'
	},
	copy: {
		copy: '複製',
		copied: '已複製',
		aria: '複製{label}'
	},
	faq: {
		title: '常見問題',
		items: [
			{
				question: '什麼是 MCP 伺服器？',
				answer: [
					'Model Context Protocol 是 AI 助理連接應用程式的標準方式。MCP 伺服器把應用程式的操作變成助理可以呼叫的工具。PostMovo 的伺服器提供你的頻道、貼文、媒體、留言和數據。'
				]
			},
			{
				question: 'MCP 連結需要保密嗎？',
				answer: [
					'不需要。{mcpUrl} 對所有人都一樣。權限來自登入你的 PostMovo 帳號，而不是連結本身。'
				]
			},
			{
				question: '我的助理會取得什麼權限？',
				answer: [
					'登入頁會在你允許之前寫明：唯讀權限（mcp:read）可查看排程和數據，完整權限（mcp:full）可建立、排程和發佈。用戶端沒有指明時會取得完整權限，所以如果只想讓它查看，請在用戶端設定裡指定 mcp:read。你可以只開放一個工作區，也可以隨時在 PostMovo 撤銷。'
				]
			},
			{
				question: '助理可以發佈到 YouTube 嗎？',
				answer: [
					'可以。它會寫標題和說明、加入影片並排程，和其他平台一樣。之後 PostMovo 會請你核准這支影片，因為 YouTube 的規定要求每次上傳都經你同意，然後準時發佈。',
					'回覆留言也一樣：要等你在 PostMovo 送出。'
				]
			},
			{
				question: '用戶端要求填寫 OAuth 用戶端 ID，該填什麼？',
				answer: [
					'任何名稱都可以：例如在 ChatGPT 填 ChatGPT，密鑰留空。Claude、Cursor、VS Code 和 Gemini CLI 會自動註冊。'
				]
			},
			{
				question: '費用是多少？',
				answer: ['MCP 伺服器不另外收費，每個方案都能用。{pricing}']
			}
		]
	},
	cta: {
		title: '讓 AI 打理你的社群媒體',
		text: '把 PostMovo MCP 連結加到你的助理，說一聲就能發到所有平台。',
		primary: '開始使用',
		secondary: '查看價格'
	}
};

export default mcp;
