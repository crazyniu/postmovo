import type en from '../en/channels';

// Channels index (`index`) and channel page (`page`) texts. One set of sentences serves all 13
// channel pages. Words in braces are filled in by the page; keep them as they are:
//   {name}         the channel's name, never translated (always Latin: keep a space beside CJK)
//   {formats}      what the channel publishes, from `pages.formats.*.title`
//   {formatsText}  the same, from `pages.formats.*.text` (starts with a CJK word, may end in Latin:
//                  put it after CJK without a space and before punctuation)
//   {names}        channel names joined as a list ("A、B和C")
//   {open}         the channels open today, joined with "or" ("A、B或C")
//   {count}        how many networks PostMovo publishes to
//   {free}         how many channels are free
//   {pricing}      the price sentence from `pricing.line`
// Product and assistant names (PostMovo, Claude, ChatGPT, Codex, MCP, REST API, SDK, CLI) stay
// in English.
const channels: typeof en = {
	index: {
		// Small label above the headline.
		tag: '{count} 個頻道',
		title: '所有頻道，一個行事曆',
		lead: '把貼文和影片排程到 {count} 個社群平台，為每個平台準備各自的版本，再看出什麼有效。有些平台必須先核准我們的應用程式，客戶才能連結；核准一個，我們就開放一個。',
		// The mark on each channel's card.
		availableNow: '現已開放',
		openingSoon: '即將開放',
		band: {
			title: '一則貼文，所有頻道',
			text: '連結你的頻道，幾分鐘內就能排好第一則貼文。最多 {free} 個頻道免費。'
		},
		faq: [
			{
				question: '現在可以連結哪些頻道？',
				answer: [
					'目前已開放 {names}。其他平台會在核准我們的應用程式後陸續開放，各頻道的頁面會顯示目前的進度。'
				]
			},
			{
				question: '為什麼平台必須先核准 PostMovo？',
				answer: [
					'許多平台會先審查應用程式，才允許它代替使用者發佈內容。這類頻道我們只在審查完成後才開放，所以你連結的頻道都會照我們說明的方式運作。'
				]
			},
			{
				question: '可以把同樣的內容發到多個頻道嗎？',
				answer: ['可以。貼文寫一次、選好頻道，排程前再為每個頻道調整各自的文字、媒體與設定。']
			},
			{
				question: '每個頻道要多少錢？',
				answer: ['{pricing}']
			},
			{
				question: '找不到你要的平台嗎？',
				answer: ['請在應用程式的「連結」對話框中提出需求。']
			}
		]
	},
	page: {
		title: '{name} 貼文排程工具：{formatsText}',
		lead: '批次排程 {name} {formatsText}，讓 AI 代理幫你起草，並在同一個儀表板管理所有留言。PostMovo 結合 AI 起草與真實的分析數據，讓你的 {name} 頻道持續更新，不必時時盯著。',
		leadPublish:
			'批次排程 {name} {formatsText}，讓 AI 代理幫你起草，並和其他頻道一起放在同一個行事曆上。你的 {name} 頻道會持續更新，不必時時盯著。',
		// The mark under the button: the channel is open, or waits for the network's approval.
		availableNow: '現已開放',
		opensWhenApproved: '{name} 核准我們的應用程式後開放',
		// Names the four cards under the headline for screen readers.
		cardsLabel: '{name} 功能',
		// Four cards are shown: `bulk` and `planner` always, `inbox` where PostMovo reads the
		// channel's comments and `everyNetwork` where it does not, `analytics` where PostMovo
		// shows the channel's numbers and `teams` where it does not.
		cards: {
			bulk: {
				title: '批次排程 {name} 貼文',
				text: '一整個月的{formatsText}，幾分鐘就能排進佇列。為 {name} 設定專屬的發文時段，PostMovo 就會讓頻道保持活躍，不用提醒，也不必臨時趕工。'
			},
			planner: {
				title: '有 AI 幫忙的 {name} 內容規劃工具',
				text: '請 Claude、ChatGPT 或 Codex 寫出一週份的 {name} 貼文。它們會用你的語氣撰寫說明文字，並以草稿形式放上你的行事曆，等你審閱。'
			},
			inbox: {
				title: '在同一個收件匣回覆所有 {name} 留言',
				text: '別再在分頁之間跳來跳去。直接在 PostMovo 裡閱讀並回覆 {name} 留言，搭配常用回覆，還能篩選出需要你親自處理的留言。'
			},
			everyNetwork: {
				title: '發佈到 {name} 和其他所有平台',
				text: '內容寫一次，就能為 {name} 和你的其他頻道準備同一則貼文的各自版本，文字、媒體與設定都能分開調整。'
			},
			analytics: {
				title: '真正幫得上忙的 {name} 數據分析',
				text: '看出哪些 {name} 貼文帶來觀看與互動，用同樣的標準比較，再多排一些已經有效的內容。'
			},
			teams: {
				title: '為團隊打造',
				text: '邀請隊友加入，決定誰撰寫 {name} 貼文、誰負責審核。'
			}
		},
		// The heading of the five picture rows.
		rows: {
			title: '規劃、排程 {name} 貼文、提升互動，一個應用程式全搞定',
			text: '{name} 貼文排程工具不該只是準時發文。PostMovo 把你的 AI 代理、共用的內容行事曆、留言收件匣和真實數據整合在一起，讓整個 {name} 行銷流程都在一個視窗裡完成，不必開五個。',
			textPublish:
				'{name} 貼文排程工具不該只是準時發文。PostMovo 把你的 AI 代理、共用的內容行事曆和團隊審核整合在一起，讓整個 {name} 流程都在一個視窗裡完成，不必開五個。',
			allInOne: {
				title: '一站式 {name} 行銷工具',
				text: '在週或月行事曆上排程{formatsText}，用 AI 起草說明文字，和隊友一起審核，全都在同一個視窗完成，專為真正把內容做出來的團隊打造。'
			},
			ai: {
				title: '用 AI 加速 {name} 內容創作',
				text: '不必再對著空白的編輯框發呆。透過 MCP 連結 Claude、ChatGPT 或 Codex，它們會用你的語氣寫好 {name} 說明文字，放進你的內容行事曆，隨時可以排程或審閱。'
			},
			// `{names}` lists this channel first, then four others.
			crossPost: {
				title: '把 {name} 內容同步發佈到所有平台',
				text: '寫一則貼文，按一下就能發佈到 {names}。每個平台都有各自的說明文字、媒體與設定。'
			},
			approvals: {
				title: '團隊審核，不必再靠試算表',
				text: '邀請編輯者、審核者和客戶加入。決定誰撰寫 {name} 貼文、誰負責審核，不必再到聊天對話裡追著要人簽核。'
			},
			// The last row: `analytics` where PostMovo shows the channel's numbers, `inbox` where
			// it does not.
			analytics: {
				title: '看出什麼在 {name} 上有效',
				text: '查看每則貼文的觀看次數與互動，排序找出成效好的貼文，再多排一些類似的內容。'
			},
			inbox: {
				title: '全部集中在一個收件匣',
				text: '把 {name} 和受眾會回應你的頻道放在一起，在同一個收件匣回覆留言。'
			}
		},
		// The sample chat drawn beside the AI row: what the person asks, what the assistant
		// answers and the text of the two posts it drafted.
		chat: {
			prompt: '幫我規劃下週介紹春季菜單的 {name} 貼文，並排進接下來的空檔時段。',
			reply: '我起草了五則 {name} 貼文，已加入你的佇列，排在週一到週五。',
			firstPost: '春天來了，我們的新菜單也來了 🌸',
			secondPost: '幕後花絮：我們的第一次日出拍攝'
		},
		youtube: {
			ai: '透過 MCP 連結 Claude、ChatGPT 或 Codex，它們會用你的語氣寫好 YouTube 標題和說明，存成草稿。每次上傳都由你在 PostMovo 裡核准。',
			prompt: '幫我規劃下週介紹春季菜單的 YouTube 影片，存成草稿。',
			reply: '我存好了週一到週五的五則 YouTube 草稿。請在 PostMovo 裡開啟，逐一核准。',
			bulk: '想加幾則就加幾則到 YouTube 佇列，或把草稿拖到行事曆上。AI 代理可以先備好一整週的草稿，由你逐一核准。',
			assistant:
				'助理可以幫你準備草稿。把它連結到 PostMovo MCP 伺服器，請它起草 YouTube 貼文，再由你在 PostMovo 裡開啟草稿，自己排程或發佈。助理看不到你的 YouTube 留言、數據和頻道資訊。',
			api: '有，用來準備草稿。REST API、SDK 和 CLI 可以建立含影片、標題和說明的 YouTube 草稿，每次上傳都由你在 PostMovo 裡核准，影片發佈時 webhook 會通知你。'
		},
		limits: {
			title: '{name} 字數與媒體限制',
			text: '一則 {name} 貼文能放多少內容。排程之前，PostMovo 會用這些限制檢查每則貼文。',
			rows: {
				text: '字數上限',
				images: '每則貼文圖片數',
				video: '影片',
				comments: '在 PostMovo 管理留言',
				insights: '「數據分析」數字',
				deletes: '刪除已發佈的貼文'
			},
			yes: '支援',
			no: '不支援',
			all: '所有媒體限制'
		},
		networks: {
			facebook: {
				connect: '用 Facebook 登入，選擇你管理的粉絲專頁。',
				rule: '一則貼文可以放多張相片或一部影片；限時動態只能放一張相片或一部影片。'
			},
			instagram: {
				connect:
					'需要商業或創作者帳號。用 Instagram 登入；帳號已連結粉絲專頁的話，也可以透過 Facebook 登入。',
				rule: '輪播可以混合相片和影片。限時動態發佈時不帶說明文字。'
			},
			threads: {
				connect: '用你的 Threads 帳號登入。',
				rule: '一個表情符號會算成不只一個字元；較長的文字可以拆成串文發佈。'
			},
			linkedin: {
				connect: '用 LinkedIn 登入，發佈到你的個人檔案或你管理的專頁。',
				rule: '除了圖片和影片，貼文也能附上 PDF、Word 或 PowerPoint 文件。串文的後續貼文會以留言顯示。'
			},
			bluesky: {
				connect:
					'輸入你的帳號代碼和應用程式密碼；密碼在 Bluesky 的 Settings › Privacy and security › App passwords 建立。',
				rule: '一則貼文只能放圖片或一部影片，不能兩者都放。GIF 動圖會以影片發佈。'
			},
			x: {
				connect: '用 X 登入。發佈到 X 需要 PostMovo 付費方案。',
				rule: '每個連結不論多長，都算相同的字數。X Premium 帳號可以寫長得多的貼文。'
			},
			tiktok: {
				connect: '用 TikTok 個人或商業帳號登入。',
				rule: '一則貼文是一部影片或一組相片，不能只有文字。'
			},
			youtube: {
				connect: '用 Google 登入，選擇頻道。',
				rule: '每次上傳一部影片，並附上標題。較短的直式或方形影片會以 Shorts 發佈。'
			},
			googlebusiness: {
				connect: '用管理商家檔案的 Google 帳號登入，選擇地點。',
				rule: '最新動態也可以是優惠或活動。Google 會先審查每一則，之後才會顯示。'
			},
			pinterest: {
				connect: '連結 Pinterest 商業帳號。',
				rule: '每個 Pin 都會放進你的一個圖版；影片 Pin 需要封面圖片。'
			},
			mastodon: {
				connect: '輸入你的伺服器網址，並在那裡登入。',
				rule: '每個連結不論多長，都算相同的字數。你的伺服器可以另訂限制。'
			},
			discord: {
				connect: '把 PostMovo 機器人加入你管理的伺服器，或貼上 Webhook 網址。',
				rule: 'PostMovo 在這裡只負責發送訊息，回覆會留在 Discord。'
			},
			telegram: {
				connect:
					'把 PostMovo 機器人加入你的頻道或群組，設為可以發文的管理員，再到那裡傳送一個指令。',
				rule: '圖片或影片下方的文字上限較短，放不下的部分會以第二則訊息送出。'
			},
			slack: {
				connect: '在你的 Slack 工作區授權 PostMovo，再選擇要發文的頻道。',
				rule: '私人頻道要先邀請 PostMovo 加入。它只會傳送你的貼文，不會讀取你們的對話。'
			},
			tumblr: {
				connect: '用 Tumblr 登入。除非另外選擇，貼文會發佈到你的主要部落格。',
				rule: '一則貼文可以放圖片或一部影片。'
			},
			wordpress: {
				connect: '輸入網站網址、使用者名稱，以及在 Users › Profile 建立的應用程式密碼。',
				rule: '文章需要標題。Markdown 會轉成標題、清單和連結。'
			},
			devto: {
				connect: '貼上 DEV 的 Settings › Extensions 裡的 API 金鑰。',
				rule: '文章需要標題，可以加標籤。封面是圖片的連結。'
			},
			hashnode: {
				connect: '貼上你的存取權杖。部落格需要 Hashnode Pro。',
				rule: '文章需要標題，並發佈到你選擇的部落格。'
			},
			nostr: {
				connect: '輸入你的私鑰，PostMovo 會加密保存。',
				rule: '中繼站可以另訂更短的上限。'
			},
			twitch: {
				connect: '用 Twitch 登入。PostMovo 會在你自己頻道的聊天室發言。',
				rule: '一則訊息是一行文字，不能附圖片。'
			},
			kick: {
				connect: '用 Kick 登入。PostMovo 會在你自己頻道的聊天室發言。',
				rule: '一則訊息是一行文字，不能附圖片。'
			},
			dribbble: {
				connect: '用 Dribbble 登入。你的帳號必須有上傳作品的權限。',
				rule: '一件作品是一張 4:3 的圖片加上標題，也可以加標籤。'
			},
			whop: {
				connect: '貼上 Whop 開發者後台的 API 金鑰。',
				rule: '每則貼文都會發佈到你選擇的論壇。'
			},
			listmonk: {
				connect: '輸入伺服器網址，以及在 Admin › Users 建立的 API 使用者。',
				rule: '一封電子報需要主旨和收件清單。'
			},
			pixelfed: {
				connect: '輸入你的伺服器網址，並在那裡登入。',
				rule: '一則貼文是一張相片或一本相簿。你的伺服器可以另訂限制。'
			},
			peertube: {
				connect: '輸入伺服器網址、使用者名稱和密碼。PostMovo 不會保存密碼。',
				rule: '影片需要標題和頻道，等伺服器處理完成後就會顯示。'
			},
			lemmy: {
				connect: '輸入伺服器網址、使用者名稱和密碼。',
				rule: '每則貼文都需要標題和社群，並遵守該社群的規則。內容可以是文字、連結或一張圖片。'
			},
			piefed: {
				connect: '輸入伺服器網址、使用者名稱和密碼。',
				rule: '每則貼文都需要標題和社群，並遵守該社群的規則。內容可以是文字、連結或一張圖片。'
			}
		},
		band: {
			title: '輕鬆經營 {name}',
			text: '提前起草一整個月的 {name} 貼文，排好在對的時間上線，把更多時間留給你喜歡的事。'
		},
		// The questions, in the order shown. `available` answers with `answerOpen`,
		// `answerDraft` or `answerLater`; `analytics` is asked only where PostMovo shows the channel's numbers.
		faq: {
			setup: {
				question: '如何用 PostMovo 在 {name} 設定自動發文？',
				answer:
					'在「頻道」中連結你的 {name} 帳號，設定發文時段，再把貼文加入 {name} 佇列。每則貼文會排進下一個空檔時段，PostMovo 會在那個時間發佈。'
			},
			bulk: {
				question: '如何一次排程多則 {name} 貼文？',
				answer:
					'想加幾則就加幾則到 {name} 佇列，或把草稿拖到行事曆上。你也可以請 AI 代理一次規劃並排好一整週。'
			},
			formats: {
				question: '可以發佈哪些內容到 {name}？',
				answer: '{formats}。編輯器會顯示 {name} 支援的設定，並在排程前檢查長度與媒體限制。'
			},
			available: {
				question: '{name} 現在可以使用嗎？',
				answerOpen: '可以。你現在就能連結 {name}。',
				answerDraft:
					'可以。你現在就能連結 {name}。在 {name} 審核直接發佈期間，貼文會以草稿形式送到你的 {name} 收件匣，由你在應用程式中發佈。',
				answerLater:
					'{name} 頻道會在 {name} 核准我們的應用程式後開放給客戶。你現在可以先用 {open} 免費開始，等開放後再連結 {name}。'
			},
			free: {
				question: '有免費的 {name} 排程工具嗎？',
				answer: '{pricing}',
				// For a channel the Free plan leaves out.
				answerPaid:
					'{name} 需要付費方案，每個頻道每月 {price} 起，年繳則為 {yearly} 起。免費方案可以連結最多 {free} 個其他頻道。'
			},
			analytics: {
				question: 'PostMovo 會顯示哪些 {name} 分析數據？',
				answer: '你的 {name} 頻道和每則貼文的觀看次數、互動與追蹤者變化，還有可以匯出的報告。'
			},
			assistant: {
				question: '可以從 Claude 或其他 AI 助理排程 {name} 貼文嗎？',
				answer:
					'可以。把你的助理連結到 PostMovo MCP 伺服器，請它起草或排程 {name} 貼文。所有內容都會出現在你的行事曆上，你可以先在那裡審閱。'
			},
			api: {
				question: 'PostMovo 有可以排程 {name} 貼文的公開 API 嗎？',
				answer:
					'有。REST API、SDK 和 CLI 建立與排程 {name} 貼文的方式和應用程式相同，貼文發佈時 webhook 會通知你。'
			}
		}
	}
};

export default channels;
