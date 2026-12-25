import type { McpMessages } from '../en/mcp';

// The page at `/mcp`. What the braces and square brackets mean is written in `../en/mcp.ts`.
const mcp: McpMessages = {
	hero: {
		label: 'PostMovo MCP 服务器',
		title: '面向 AI 智能体的社交媒体 MCP 服务器',
		bullets: [
			'适用于 Claude、ChatGPT、Cursor、Codex 和任何 MCP 客户端',
			'开口说一声，就能排期并发布到 {count} 个平台',
			'一段提示词，加一次浏览器登录，不需要 API 密钥'
		],
		cta: '开始使用',
		docs: '阅读文档',
		note: 'PostMovo MCP 让 AI 智能体通过 Model Context Protocol 使用你的 PostMovo 账号。请始终有人参与把关。查看每一篇 [AI 智能体指南]。'
	},
	what: {
		title: '什么是社交媒体 MCP 服务器？',
		text: '社交媒体 MCP 服务器让 AI 助手替你发帖。PostMovo 的服务器把你的渠道、帖子、媒体、评论和数据变成工具，Claude、ChatGPT 或 Cursor 就能按你的要求起草、排期和发布。',
		ask: {
			title: '用平常的话说就行',
			text: '告诉 AI 发什么、什么时候发。它会替你写好、排期并发布。'
		},
		networks: {
			title: '一次发到 {count} 个平台',
			text: '在一个对话里发布到 YouTube、TikTok、Instagram、LinkedIn、X 等平台。'
		},
		connect: {
			title: '一段提示词，连接一次',
			text: '不用安装。把一段提示词交给 ChatGPT、Claude、Cursor 或 Codex，再登录即可。'
		},
		schedule: {
			title: '提前排期',
			text: '让 AI 规划一周的内容并选好时间，PostMovo 会按时发布。'
		},
		results: {
			title: '数据和评论',
			text: 'AI 可以读取帖子数据和收件箱里的评论，并回复评论。'
		},
		account: {
			title: '始终在你的账号里',
			text: '连接时用你自己的 PostMovo 账号登录，可以只开放一个工作区，也可以开放全部。'
		}
	},
	tools: {
		title: 'PostMovo MCP 能做什么？',
		text: '这些是你的 AI 能用的工具。只读权限用来查看内容；完整权限还包括会改动帖子或发送到平台的工具。',
		tool: '工具',
		does: '作用',
		readOnly: '只读',
		full: '完整权限',
		yes: '是',
		no: '否',
		reference: '完整说明见[工具参考]。',
		list: {
			list_workspaces: '列出你可以使用的工作区',
			list_accounts: '列出你已连接的渠道',
			list_posts: '按状态或日期查找帖子',
			get_post: '读取一条帖子和它的各个版本',
			validate_post: '按每个平台的规则检查帖子',
			suggest_next_slot: '查找下一个空闲的发布时间',
			get_post_metrics: '读取帖子的数据',
			list_inbox: '读取收件箱里的评论',
			create_post: '保存一份新草稿',
			set_post_variants: '为每个渠道写一个版本',
			upload_media_from_url: '通过链接添加媒体',
			add_post_to_queue: '把帖子加入渠道的队列',
			schedule_post: '把帖子排到指定时间',
			publish_post_now: '立即发布帖子',
			retry_failed_variants: '重试被平台拒绝的版本',
			reply_to_comment: '回复评论',
			pause_channel_queue: '暂停渠道的队列'
		}
	},
	connect: {
		title: '如何把 AI 智能体连接到 PostMovo MCP 服务器？',
		text: '粘贴一段提示词，登录，然后直接提要求。只需几分钟。',
		promptTitle: '把这段提示词交给你的智能体',
		promptText: '每个智能体都用同一段提示词，里面没有任何机密。',
		promptLabel: '设置提示词',
		linkText: '你的客户端只要求填写地址？粘贴这个链接。',
		linkLabel: 'PostMovo MCP 链接',
		signInTitle: '登录并允许访问',
		signInText:
			'客户端会在浏览器中打开 PostMovo 登录页。选择工作区，点“允许访问”，然后问一句“列出我已连接的渠道”，确认连接成功。',
		points: ['不用复制 API 密钥', '开放一个工作区或全部', '随时可以在 PostMovo 中撤销'],
		steps: [
			'复制设置提示词。',
			'粘贴到你的智能体里。它会添加服务器，或告诉你该点哪里。',
			'客户端提示时登录 PostMovo，并允许访问。',
			'让智能体发帖。先从草稿开始。'
		],
		setUp: '设置 {name}',
		taglines: {
			claude: '在网页、桌面或手机上告诉 Claude，让它规划和排期帖子。',
			chatgpt: '在 ChatGPT 对话里起草、排期和发布。',
			cursor: '在哪个编辑器里上线，就在哪个编辑器里宣布。'
		}
	},
	clients: {
		title: '各客户端的安装方法',
		text: '大多数客户端用同一个链接。每篇指南都有具体步骤，以及连接不上时怎么办。',
		client: '客户端',
		where: '在哪里添加',
		setup: '设置',
		guide: '{name} 指南',
		guidesTitle: '各智能体的设置指南',
		surfaces: {
			chatgpt: 'ChatGPT 中的自定义连接器',
			claude: '网页、桌面和手机通用的自定义连接器',
			codex: 'config.toml 中的远程 MCP',
			'claude-code': '一条终端命令',
			cursor: 'Cursor 中的 mcp.json',
			'gemini-cli': 'Gemini CLI 中的 settings.json',
			'github-copilot': 'VS Code 中的 MCP 服务器',
			'vs-code': 'MCP: Add Server',
			grok: '自定义连接器或 Grok Build CLI',
			'grok-bot': 'HTTP API 技能',
			openclaw: 'openclaw mcp',
			hermes: 'OAuth MCP 服务器',
			opencode: 'opencode.json',
			perplexity: '远程连接器',
			devin: 'MCP Marketplace',
			antigravity: '本地桥接'
		}
	},
	cli: {
		title: '你的智能体不支持 MCP？',
		text: '只要能运行 shell 命令，就能使用 PostMovo CLI。每个命令都能输出 JSON，智能体可以直接读取结果，不用猜。机器人和你自己的应用可以使用 API。',
		cliDocs: 'CLI 文档',
		apiDocs: 'API 文档',
		agents: '所有 AI 智能体'
	},
	orbit: {
		title: '一个 MCP 链接，管好你的所有渠道',
		text: '在 PostMovo 中连接一次账号，任何 MCP 客户端就都能往这些账号发帖，PostMovo 会在你设定的时间发布。'
	},
	security: {
		title: 'PostMovo MCP 服务器安全吗？',
		text: 'AI 只在你的 PostMovo 账号里工作，权限由你批准。',
		oauth: {
			title: 'OAuth 登录，不需要 API 密钥',
			text: '客户端会在浏览器中打开 PostMovo 登录页。不用把密钥或密码粘贴到对话里。'
		},
		access: {
			title: '只读或完整权限',
			text: '客户端申请 mcp:read 可查看排期和数据，申请 mcp:full 可创建、排期和发布。登录页会写明是哪一种。'
		},
		channels: {
			title: '只限你已连接的渠道',
			text: 'AI 只能使用你在 PostMovo 工作区里连接的渠道，并遵守每个平台的规则。'
		},
		revoke: {
			title: '随时撤销',
			text: '你可以随时在 PostMovo 中取消客户端的权限。草稿会留在日历上，等你检查。'
		}
	},
	chats: {
		title: '你可以让 AI 做什么？',
		text: '你会交给社媒同事做的事，都可以交给它。以下是示例对话。',
		claude: {
			prompt: '列出我已连接的渠道，然后为每个渠道起草一条介绍新功能的帖子。',
			reply: '你已连接 YouTube、TikTok 和 Instagram。我存了三份草稿，每个渠道一份，请你检查。',
			done: '已在 PostMovo 中存为草稿'
		},
		chatgpt: {
			prompt: '把这周的三个视频排到 YouTube，每天上午 10 点一个。',
			reply: '搞定。周一、周二和周三上午 10:00 已排到 YouTube。请在 PostMovo 里批准这些视频。',
			done: '已在 PostMovo 中排期'
		},
		cursor: {
			prompt: '上周哪条帖子的观看次数最多？回复一下它的新评论。',
			reply: '观看次数最多的是你的发布视频。有两条新评论询问价格，我已经回复了。',
			done: '已在 PostMovo 中回复'
		}
	},
	platforms: {
		title: '我的 AI 可以发布到哪些平台？',
		text: 'PostMovo 支持的所有平台，共 {count} 个。',
		availableNow: '（现已开放）',
		open: '其中 {live} 个现已开放；其他平台批准我们的应用后就会开放。',
		youtube: '在 YouTube 上，每个视频和每条评论回复都要等你在 PostMovo 里批准后才会发出。',
		approval: '了解批准流程'
	},
	copy: {
		copy: '复制',
		copied: '已复制',
		aria: '复制{label}'
	},
	faq: {
		title: '常见问题',
		items: [
			{
				question: '什么是 MCP 服务器？',
				answer: [
					'Model Context Protocol 是 AI 助手连接应用的标准方式。MCP 服务器把应用的操作变成助手可以调用的工具。PostMovo 的服务器提供你的渠道、帖子、媒体、评论和数据。'
				]
			},
			{
				question: 'MCP 链接需要保密吗？',
				answer: [
					'不需要。{mcpUrl} 对所有人都一样。权限来自登录你的 PostMovo 账号，而不是链接本身。'
				]
			},
			{
				question: '我的助手会得到什么权限？',
				answer: [
					'登录页会在你允许之前写明：只读权限（mcp:read）可查看排期和数据，完整权限（mcp:full）可创建、排期和发布。客户端没有指明时会得到完整权限，所以如果只想让它查看，请在客户端配置里设为 mcp:read。你可以只开放一个工作区，也可以随时在 PostMovo 中撤销。'
				]
			},
			{
				question: '助手可以发布到 YouTube 吗？',
				answer: [
					'可以。它会写标题和简介、添加视频并排期，和其他平台一样。之后 PostMovo 会请你批准这个视频，因为 YouTube 的规则要求每次上传都经你同意，然后到时间发布。',
					'回复评论也一样：要等你在 PostMovo 里发送。'
				]
			},
			{
				question: '客户端要求填写 OAuth 客户端 ID，该填什么？',
				answer: [
					'任何名称都可以：例如在 ChatGPT 中填 ChatGPT，密钥留空。Claude、Cursor、VS Code 和 Gemini CLI 会自动注册。'
				]
			},
			{
				question: '费用是多少？',
				answer: ['MCP 服务器不另外收费，每个套餐都能用。{pricing}']
			}
		]
	},
	cta: {
		title: '让 AI 打理你的社交媒体',
		text: '把 PostMovo MCP 链接添加到你的助手，说一声就能发到所有平台。',
		primary: '开始使用',
		secondary: '查看价格'
	}
};

export default mcp;
