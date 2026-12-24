import type en from '../en/channels';

// The channels page (`index`) and each channel's page (`page`). Filled in by the page:
//   {name}         the channel's name, always Latin letters, so it takes a space on each side
//                  next to Chinese text
//   {formats}      what the channel publishes (`pages.formats.*.title`)
//   {formatsText}  the same inside a sentence (`pages.formats.*.text`); both end in a Chinese
//                  character and may start with a Latin word, so they stand at the start, after
//                  punctuation or after "{name} "
//   {names}        channel names joined as a list ("A、B和C")
//   {open}         the channels open today, joined with "或"
//   {count}        how many networks PostMovo publishes to
//   {free}         how many channels are free
//   {pricing}      the price sentence from `pricing.line`
const channels: typeof en = {
	index: {
		// Small capitals above the headline.
		tag: '{count} 个渠道',
		title: '所有渠道，一个日历',
		lead: '把帖子和视频定时发布到 {count} 个社交平台，每个平台各有一个版本，还能看清什么内容有效。有些平台要先审核通过我们的应用，客户才能连接；审核通过一个，我们就开放一个。',
		// The mark on each channel's card.
		availableNow: '现已开放',
		openingSoon: '即将开放',
		band: {
			title: '一条帖子，所有渠道',
			text: '几分钟就能连接渠道、排好第一条帖子。最多 {free} 个渠道免费。'
		},
		faq: [
			{
				question: '现在可以连接哪些渠道？',
				answer: [
					'{names} 现已开放。其他渠道会在各平台审核通过我们的应用后陆续开放，进度可以在各自的页面上查看。'
				]
			},
			{
				question: '为什么社交平台要审核 PostMovo？',
				answer: [
					'很多平台会先审核应用，通过后应用才能代用户发布内容。这类渠道我们只在审核完成后才开放，所以你连接的每个渠道，用起来都和我们说的一样。'
				]
			},
			{
				question: '可以把同一内容发到多个渠道吗？',
				answer: ['可以。帖子写一次，选好渠道，排期前为每个渠道单独调整文案、媒体和设置。']
			},
			{
				question: '每个渠道多少钱？',
				answer: ['{pricing}']
			},
			{
				question: '没找到你要的平台？',
				answer: ['在应用的“连接”对话框里提交需求即可。']
			}
		]
	},
	page: {
		title: '{name} 定时发布工具：{formatsText}',
		lead: '批量排期 {name} {formatsText}，让 AI 智能体帮你起草，在一个面板里管理所有评论。PostMovo 把 AI 起草和真实数据结合在一起，你的 {name} 渠道会持续更新，不用你一直盯着。',
		leadPublish:
			'批量排期 {name} {formatsText}，让 AI 智能体帮你起草，和其他渠道放在同一个日历上查看。你的 {name} 渠道会持续更新，不用你一直盯着。',
		// The mark under the button: the channel is open, or waits for the network's approval.
		availableNow: '现已开放',
		opensWhenApproved: '{name} 审核通过我们的应用后开放',
		// Names the four cards under the headline for screen readers.
		cardsLabel: '{name} 功能',
		// Four cards are shown: `bulk` and `planner` always, `inbox` where PostMovo reads the
		// channel's comments and `everyNetwork` where it does not, `analytics` where PostMovo
		// shows the channel's numbers and `teams` where it does not.
		cards: {
			bulk: {
				title: '批量排期 {name} 帖子',
				text: '{formatsText}，几分钟就能排满一整个月。给 {name} 设好专属的发布时间，PostMovo 会让渠道一直保持活跃，不用提醒，也不用临时赶工。'
			},
			planner: {
				title: 'AI 驱动的 {name} 内容规划',
				text: '让 Claude、ChatGPT 或 Codex 准备一周的 {name} 帖子。它们会用你的口吻写好文案，以草稿的形式放进你的日历，等你审核。'
			},
			inbox: {
				title: '在一个收件箱里回复所有 {name} 评论',
				text: '不用再在标签页之间来回切换。在 PostMovo 里查看并回复 {name} 评论，有快捷回复可用，还能筛出需要你亲自处理的那些。'
			},
			everyNetwork: {
				title: '发布到 {name} 和其他所有平台',
				text: '帖子写一次，{name} 和你的其他渠道各有一个版本，文案、媒体和设置都可以单独调整。'
			},
			analytics: {
				title: '真正有用的 {name} 数据分析',
				text: '看清哪些 {name} 帖子带来了浏览和互动，用同一标准比较，再多排一些已经见效的内容。'
			},
			teams: {
				title: '为团队而生',
				text: '邀请队友加入，决定谁来写 {name} 帖子、谁来审批。'
			}
		},
		// The heading of the five picture rows.
		rows: {
			title: '规划、排期 {name} 帖子，提升互动，一个应用全搞定',
			text: '一款 {name} 排期工具，不该只会按时发帖。PostMovo 把你的 AI 智能体、共享内容日历、评论收件箱和真实数据放在一起，整套 {name} 营销流程在一个窗口里就能完成，不用开五个。',
			textPublish:
				'一款 {name} 排期工具，不该只会按时发帖。PostMovo 把你的 AI 智能体、共享内容日历和团队审批放在一起，整套 {name} 流程在一个窗口里就能完成，不用开五个。',
			allInOne: {
				title: '一站式 {name} 营销工具',
				text: '{formatsText}，直接排进周视图或月视图的日历；文案用 AI 起草，和队友一起审批，全在一个窗口里完成，为实干的团队打造。'
			},
			ai: {
				title: '用 AI 为 {name} 内容创作提速',
				text: '告别空白的编辑框。通过 MCP 连接 Claude、ChatGPT 或 Codex，它们会用你的语气写好 {name} 文案，放进你的内容日历，随时可以排期或审核。'
			},
			// `{names}` lists this channel first, then four others.
			crossPost: {
				title: '把 {name} 内容同步发到所有平台',
				text: '帖子写一次，一键发布到 {names}。每个平台都有各自的文案、媒体和设置。'
			},
			approvals: {
				title: '团队审批，不再靠表格',
				text: '邀请编辑、审核人和客户加入。决定谁来写 {name} 帖子、谁来审批，不用再在聊天群里追着要确认。'
			},
			// The last row: `analytics` where PostMovo shows the channel's numbers, `inbox` where
			// it does not.
			analytics: {
				title: '看清 {name} 上什么内容有效',
				text: '查看每条帖子的浏览量和互动量，排序找出效果好的帖子，把类似的内容多排一些。'
			},
			inbox: {
				title: '一个收件箱，全都在',
				text: '把 {name} 和受众会留言的渠道放在一起，在一个收件箱里回复评论。'
			}
		},
		// The sample chat drawn beside the AI row: what the person asks, what the assistant
		// answers and the text of the two posts it drafted.
		chat: {
			prompt: '围绕我们的春季菜单规划下周的 {name} 帖子，并排进接下来的空闲时段。',
			reply: '我起草了五条 {name} 帖子，已排进你周一到周五的队列。',
			firstPost: '春天来了，我们的新菜单也来了 🌸',
			secondPost: '幕后花絮：我们的第一次日出拍摄'
		},
		youtube: {
			ai: '通过 MCP 连接 Claude、ChatGPT 或 Codex，它们会用你的语气写好 YouTube 标题和简介，存成草稿。每次上传都由你在 PostMovo 里批准。',
			prompt: '围绕我们的春季菜单规划下周的 YouTube 视频，存成草稿。',
			reply: '我存好了周一到周五的五条 YouTube 草稿。请在 PostMovo 里打开，逐条批准。',
			bulk: '往 YouTube 队列里加多少条帖子都行，也可以把草稿拖到日历上。AI 智能体可以先备好一整周的草稿，由你逐条批准。',
			assistant:
				'助手可以帮你准备草稿。把它连接到 PostMovo MCP 服务器，让它起草 YouTube 帖子，然后你在 PostMovo 里打开草稿，自己排期或发布。助手看不到你的 YouTube 评论、数据和频道信息。',
			api: '有，用来准备草稿。REST API、SDK 和 CLI 可以创建带视频、标题和简介的 YouTube 草稿，每次上传都由你在 PostMovo 里批准，视频发布时 Webhook 会通知你。'
		},
		limits: {
			title: '{name} 字数与媒体限制',
			text: '一条 {name} 帖子能放多少内容。定时之前，PostMovo 会按这些限制检查每条帖子。',
			rows: {
				text: '字数上限',
				images: '每条帖子图片数',
				video: '视频',
				comments: '在 PostMovo 管理评论',
				insights: '“洞察”中的数据',
				deletes: '删除已发送的帖子'
			},
			yes: '支持',
			no: '不支持',
			all: '所有媒体限制'
		},
		networks: {
			facebook: {
				connect: '用 Facebook 登录，选择你管理的公共主页。',
				rule: '一条帖子可以放多张照片或一个视频；快拍只能放一张照片或一个视频。'
			},
			instagram: {
				connect:
					'需要商业或创作者账号。用 Instagram 登录；账号已关联公共主页的话，也可以通过 Facebook 登录。',
				rule: '轮播可以混合照片和视频。快拍发布时不带说明文字。'
			},
			threads: {
				connect: '用你的 Threads 账号登录。',
				rule: '一个表情符号会算成不止一个字符；较长的文字可以拆成串文发布。'
			},
			linkedin: {
				connect: '用 LinkedIn 登录，发布到你的个人档案或你管理的主页。',
				rule: '除了图片和视频，帖子还能附上 PDF、Word 或 PowerPoint 文档。串文的后续帖子会显示为评论。'
			},
			bluesky: {
				connect:
					'输入你的用户名和应用密码；密码在 Bluesky 的 Settings › Privacy and security › App passwords 里创建。',
				rule: '一条帖子只能放图片或一个视频，不能两者都放。GIF 动图会作为视频发布。'
			},
			x: {
				connect: '用 X 登录。发布到 X 需要 PostMovo 付费方案。',
				rule: '每个链接不论多长，都算相同的字数。X Premium 账号可以写长得多的帖子。'
			},
			tiktok: {
				connect: '用 TikTok 个人或商业账号登录。',
				rule: '一条帖子是一个视频或一组照片，不能只有文字。'
			},
			youtube: {
				connect: '用 Google 登录，选择频道。',
				rule: '每次上传一个视频，并带上标题。较短的竖版或方形视频会作为 Shorts 发布。'
			},
			googlebusiness: {
				connect: '用管理商家资料的 Google 账号登录，选择地点。',
				rule: '动态也可以是优惠或活动。Google 会先审核每一条，之后才会显示。'
			},
			pinterest: {
				connect: '连接 Pinterest 商业账号。',
				rule: '每个 Pin 都会放进你的一个图板；视频 Pin 需要封面图片。'
			},
			mastodon: {
				connect: '输入你的服务器地址，并在那里登录。',
				rule: '每个链接不论多长，都算相同的字数。你的服务器可以另设限制。'
			},
			discord: {
				connect: '把 PostMovo 机器人加入你管理的服务器，或粘贴 Webhook 地址。',
				rule: 'PostMovo 在这里只负责发送消息，回复会留在 Discord。'
			},
			telegram: {
				connect:
					'把 PostMovo 机器人加入你的频道或群组，设为可以发帖的管理员，再到那里发送一条指令。',
				rule: '图片或视频下方的文字上限较短，放不下的部分会作为第二条消息发出。'
			},
			slack: {
				connect: '在你的 Slack 工作区里授权 PostMovo，再选择要发布到的频道。',
				rule: '私有频道需要先邀请 PostMovo 加入。它只发送你的帖子，不会读取你们的对话。'
			},
			tumblr: {
				connect: '用 Tumblr 登录。除非另外选择，帖子会发布到你的主博客。',
				rule: '一条帖子可以放图片或一个视频。'
			},
			wordpress: {
				connect: '输入网站地址、用户名，以及在 Users › Profile 创建的应用密码。',
				rule: '文章需要标题。Markdown 会转成标题、列表和链接。'
			},
			devto: {
				connect: '粘贴 DEV 的 Settings › Extensions 里的 API 密钥。',
				rule: '文章需要标题，可以加标签。封面是图片的链接。'
			},
			hashnode: {
				connect: '粘贴你的访问令牌。博客需要 Hashnode Pro。',
				rule: '文章需要标题，并发布到你选择的博客。'
			},
			nostr: {
				connect: '输入你的私钥，PostMovo 会加密保存。',
				rule: '中继可以另设更短的上限。'
			},
			twitch: {
				connect: '用 Twitch 登录。PostMovo 会在你自己频道的聊天室发言。',
				rule: '一条消息是一行文字，不能附图片。'
			},
			kick: {
				connect: '用 Kick 登录。PostMovo 会在你自己频道的聊天室发言。',
				rule: '一条消息是一行文字，不能附图片。'
			},
			dribbble: {
				connect: '用 Dribbble 登录。你的账号必须有上传作品的权限。',
				rule: '一件作品是一张 4:3 的图片加上标题，也可以加标签。'
			},
			whop: {
				connect: '粘贴 Whop 开发者后台的 API 密钥。',
				rule: '每条帖子都会发布到你选择的论坛。'
			},
			listmonk: {
				connect: '输入服务器地址，以及在 Admin › Users 创建的 API 用户。',
				rule: '一封邮件需要主题和收件列表。'
			},
			pixelfed: {
				connect: '输入你的服务器地址，并在那里登录。',
				rule: '一条帖子是一张照片或一个相册。你的服务器可以另设限制。'
			},
			peertube: {
				connect: '输入服务器地址、用户名和密码。PostMovo 不会保存密码。',
				rule: '视频需要标题和频道，等服务器处理完成后就会显示。'
			},
			lemmy: {
				connect: '输入服务器地址、用户名和密码。',
				rule: '每条帖子都需要标题和社区，并遵守该社区的规则。内容可以是文字、链接或一张图片。'
			},
			piefed: {
				connect: '输入服务器地址、用户名和密码。',
				rule: '每条帖子都需要标题和社区，并遵守该社区的规则。内容可以是文字、链接或一张图片。'
			}
		},
		band: {
			title: '让 {name} 运营省心省力',
			text: '提前写好一个月的 {name} 帖子，排好在合适的时间发布，把更多时间留给你热爱的事。'
		},
		// The questions, in the order shown. `available` answers with `answerOpen`,
		// `answerDraft` or `answerLater`; `analytics` is asked only where PostMovo shows the channel's numbers.
		faq: {
			setup: {
				question: '怎么用 PostMovo 在 {name} 上设置自动发帖？',
				answer:
					'在“渠道”里连接你的 {name} 账号，设好发布时间，再把帖子加入 {name} 队列。每条帖子会占用下一个空闲时间，PostMovo 到点就会发布。'
			},
			bulk: {
				question: '怎么一次排期多条 {name} 帖子？',
				answer:
					'往 {name} 队列里加多少条帖子都行，也可以把草稿拖到日历上。还可以让 AI 智能体一次规划并排好一整周的内容。'
			},
			formats: {
				question: '{name} 上可以发布哪些内容？',
				answer: '{formats}。编辑器会显示 {name} 支持的设置，并在排期前检查字数和媒体限制。'
			},
			available: {
				question: '{name} 现在可以用了吗？',
				answerOpen: '可以。现在就能连接 {name}。',
				answerDraft:
					'可以。你现在就能连接 {name}。在 {name} 审核直接发布期间，帖子会以草稿形式送到你的 {name} 收件箱，由你在应用中发布。',
				answerLater:
					'{name} 渠道会在 {name} 审核通过我们的应用后向客户开放。现在可以先用 {open} 免费开始，等 {name} 开放后再连接。'
			},
			free: {
				question: '有免费的 {name} 排期工具吗？',
				answer: '{pricing}',
				// For a channel the Free plan leaves out.
				answerPaid:
					'{name} 需要付费版，每个渠道每月 {price} 起，按年付费则为 {yearly} 起。免费版可以连接最多 {free} 个其他渠道。'
			},
			analytics: {
				question: 'PostMovo 提供哪些 {name} 数据分析？',
				answer: '你的 {name} 渠道和每条帖子的浏览量、互动量和粉丝变化，还有一份可以导出的报告。'
			},
			assistant: {
				question: '可以用 Claude 或其他 AI 助手排期 {name} 帖子吗？',
				answer:
					'可以。把助手连接到 PostMovo MCP 服务器，让它起草或排期 {name} 帖子。所有内容都会出现在你的日历上，你可以先审核。'
			},
			api: {
				question: 'PostMovo 有用于 {name} 排期的公开 API 吗？',
				answer:
					'有。REST API、SDK 和 CLI 可以像应用里一样创建并排期 {name} 帖子，帖子发布时 Webhook 会通知你。'
			}
		}
	}
};

export default channels;
