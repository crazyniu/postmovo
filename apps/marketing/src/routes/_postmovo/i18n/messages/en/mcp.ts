// The page at `/mcp`. Claim only what the MCP server does today: the tools and their access levels
// come from the tool reference in the docs.
//
// Words in braces are filled in by the page: `{count}` (how many networks), `{name}` (a client's
// name), `{mcpUrl}`, `{pricing}` (the price sentence of the pricing page), `{live}` (how many
// networks are open) and `{label}`. Words in square brackets are a link: keep one bracketed part.
// Tool names, `mcp:read`, `mcp:full`, file names, commands and product names stay as they are.
// "Allow access" is the button on PostMovo's sign-in page: write what the app says there.
const mcp = {
	hero: {
		label: 'PostMovo MCP server',
		title: 'Social Media MCP Server for AI Agents',
		bullets: [
			'Works with Claude, ChatGPT, Cursor, Codex and any MCP client',
			'Schedule and publish to {count} networks by asking',
			'One prompt and a browser sign-in. No API key'
		],
		cta: 'Get started',
		docs: 'Read the docs',
		note: 'PostMovo MCP lets AI agents use your PostMovo account through the Model Context Protocol. Please make sure there is always a human in the loop. See every [AI agent guide].'
	},
	what: {
		title: 'What is a social media MCP server?',
		text: 'A social media MCP server lets an AI assistant post for you. PostMovo’s server exposes your channels, posts, media, comments and numbers as tools, so Claude, ChatGPT or Cursor can draft, schedule and publish when you ask.',
		ask: {
			title: 'Just ask, in plain English',
			text: 'Tell your AI what to post and when. It writes it, schedules it and publishes it for you.'
		},
		networks: {
			title: '{count} networks at once',
			text: 'Post to YouTube, TikTok, Instagram, LinkedIn, X and more from a single conversation.'
		},
		connect: {
			title: 'Connect once with a prompt',
			text: 'No installs. Give ChatGPT, Claude, Cursor or Codex one prompt and sign in.'
		},
		schedule: {
			title: 'Schedule ahead',
			text: 'Ask your AI to plan a week of content and pick the times. PostMovo publishes on schedule.'
		},
		results: {
			title: 'Results and comments',
			text: 'Your AI can read post numbers and the comments in your Inbox, and reply to them.'
		},
		account: {
			title: 'Stays in your account',
			text: 'The connection signs in with your own PostMovo account, for one workspace or all of them.'
		}
	},
	tools: {
		title: 'What can PostMovo MCP do?',
		text: 'These are the tools your AI gets. Read-only access covers looking things up; full access adds the tools that change posts or reach a network.',
		tool: 'Tool',
		does: 'What it does',
		readOnly: 'Read-only',
		full: 'Full access',
		yes: 'Yes',
		no: 'No',
		reference: 'Full descriptions in the [tool reference].',
		list: {
			list_workspaces: 'List the workspaces you can use',
			list_accounts: 'List your connected channels',
			list_posts: 'Find posts by status or date',
			get_post: 'Read one post and its variants',
			validate_post: 'Check a post against each network’s rules',
			suggest_next_slot: 'Find the next open posting time',
			get_post_metrics: 'Read a post’s numbers',
			list_inbox: 'Read the comments in your Inbox',
			create_post: 'Save a new draft',
			set_post_variants: 'Write a version for each channel',
			upload_media_from_url: 'Attach media from a link',
			add_post_to_queue: 'Add a post to a channel’s queue',
			schedule_post: 'Schedule a post for a set time',
			publish_post_now: 'Publish a post right away',
			retry_failed_variants: 'Retry variants a network rejected',
			reply_to_comment: 'Reply to a comment',
			pause_channel_queue: 'Pause a channel’s queue'
		}
	},
	connect: {
		title: 'How do I connect an AI agent to the PostMovo MCP server?',
		text: 'Paste one prompt, sign in, and ask. It takes a few minutes.',
		promptTitle: 'Give your agent this prompt',
		promptText: 'The same prompt for every agent. It holds no secret.',
		promptLabel: 'Setup prompt',
		linkText: 'Does your client only ask for an address? Paste this link.',
		linkLabel: 'PostMovo MCP link',
		signInTitle: 'Sign in and allow access',
		signInText:
			'Your client opens a PostMovo sign-in in the browser. Pick the workspace, choose Allow access, then ask “list my connected channels” to check the connection.',
		points: [
			'No API key to copy',
			'One workspace or all of them',
			'Revoke from PostMovo at any time'
		],
		steps: [
			'Copy the setup prompt.',
			'Paste it into your agent. It adds the server, or shows you where to click.',
			'Sign in to PostMovo when the client asks and allow access.',
			'Ask your agent to post. Start with drafts.'
		],
		setUp: 'Set up {name}',
		taglines: {
			claude: 'Plan and schedule posts by asking Claude on the web, desktop or phone.',
			chatgpt: 'Draft, schedule and publish from a ChatGPT conversation.',
			cursor: 'Announce what you just shipped from the editor you shipped it in.'
		}
	},
	clients: {
		title: 'Install reference by client',
		text: 'Most clients use the same link. Each guide has the exact steps and what to do if it doesn’t connect.',
		client: 'Client',
		where: 'Where you add it',
		setup: 'Setup',
		guide: '{name} guide',
		guidesTitle: 'Setup guides by agent',
		// Where each client takes the connection. Labels and file names a client shows stay in English.
		surfaces: {
			chatgpt: 'Custom connector in ChatGPT',
			claude: 'Custom connector for web, desktop and phone',
			codex: 'Remote MCP in config.toml',
			'claude-code': 'One terminal command',
			cursor: 'mcp.json in Cursor',
			'gemini-cli': 'settings.json in Gemini CLI',
			'github-copilot': 'MCP server in VS Code',
			'vs-code': 'MCP: Add Server',
			grok: 'Custom connector or Grok Build CLI',
			'grok-bot': 'HTTP API skill',
			openclaw: 'openclaw mcp',
			hermes: 'OAuth MCP server',
			opencode: 'opencode.json',
			perplexity: 'Remote connector',
			devin: 'MCP Marketplace',
			antigravity: 'Local bridge'
		}
	},
	cli: {
		title: 'Using an agent that does not support MCP?',
		text: 'Any agent that runs shell commands can use the PostMovo CLI. Every command can print JSON, so the agent reads results instead of guessing. Bots and your own apps can use the API.',
		cliDocs: 'CLI docs',
		apiDocs: 'API docs',
		agents: 'All AI agents'
	},
	orbit: {
		title: 'One MCP link powers every channel you run',
		text: 'Connect your accounts in PostMovo once. Any MCP client can then post to any of them, and PostMovo publishes at the time you set.'
	},
	security: {
		title: 'Is the PostMovo MCP server secure?',
		text: 'Your AI works inside your PostMovo account, with the access you approve.',
		oauth: {
			title: 'OAuth sign-in, no API key',
			text: 'Your client opens a PostMovo sign-in in the browser. No key or password is pasted into a chat.'
		},
		access: {
			title: 'Read-only or full access',
			text: 'Your client asks for mcp:read to review schedules and results, or mcp:full to create, schedule and publish. The sign-in page shows which.'
		},
		channels: {
			title: 'Only your connected channels',
			text: 'Your AI reaches only the channels connected in your PostMovo workspace, within each network’s rules.'
		},
		revoke: {
			title: 'Revoke at any time',
			text: 'Remove a client’s access from PostMovo whenever you like. Drafts stay on your calendar for review.'
		}
	},
	chats: {
		title: 'What can you ask your AI to do?',
		text: 'Anything you would ask a teammate who runs your social accounts. Sample conversations.',
		claude: {
			prompt: 'List my connected channels, then draft a post announcing our new feature for each.',
			reply:
				'You have YouTube, TikTok and Instagram connected. I saved three drafts, one per channel, for your review.',
			done: 'Saved as drafts in PostMovo'
		},
		chatgpt: {
			prompt: 'Schedule this week’s three videos to YouTube, one per day at 10am.',
			reply:
				'Done. Monday, Tuesday and Wednesday at 10:00 AM are booked on YouTube. Please approve the videos in PostMovo.',
			done: 'Scheduled in PostMovo'
		},
		cursor: {
			prompt: 'Which of last week’s posts got the most views? Reply to new comments on it.',
			reply:
				'Your launch video led with the most views. I replied to the two new comments that asked about pricing.',
			done: 'Replied in PostMovo'
		}
	},
	// The list of every network, which the AI agent pages show too.
	platforms: {
		title: 'Which platforms can my AI post to?',
		text: 'Every network PostMovo supports, {count} in total.',
		availableNow: '(available now)',
		open: '{live} of them are open today; the others open as each network approves our app.',
		youtube:
			'On YouTube, every video and every reply to a comment waits until you approve it in PostMovo.',
		approval: 'How approval works'
	},
	// The button on a block of text to copy. `aria` names it for screen readers.
	copy: {
		copy: 'Copy',
		copied: 'Copied',
		aria: 'Copy {label}'
	},
	faq: {
		title: 'Frequently Asked Questions',
		items: [
			{
				question: 'What is an MCP server?',
				answer: [
					'The Model Context Protocol is the standard way AI assistants connect to apps. An MCP server exposes an app’s actions as tools the assistant can call. PostMovo’s server exposes your channels, posts, media, comments and numbers.'
				]
			},
			{
				question: 'Is the MCP link secret?',
				answer: [
					'No. {mcpUrl} is the same for everyone. Access comes from signing in to your PostMovo account, not from the link.'
				]
			},
			{
				question: 'What access does my assistant get?',
				answer: [
					'The sign-in page shows it before you allow it: read-only access (mcp:read) to review schedules and results, or full access (mcp:full) to create, schedule and publish. A client that asks for neither gets full access, so set mcp:read in its configuration when it should only look. You can limit the connection to one workspace and revoke it from PostMovo at any time.'
				]
			},
			{
				question: 'Can my assistant post to YouTube?',
				answer: [
					'Yes. It writes the title and the description, adds the video and schedules it as on every other network. PostMovo then asks you to approve the video, because YouTube’s rules want your approval of each upload, and publishes it at its time.',
					'The same goes for a reply to a comment: it waits until you send it in PostMovo.'
				]
			},
			{
				question: 'My client asks for an OAuth client ID. What do I enter?',
				answer: [
					'Any name works: enter ChatGPT in ChatGPT, for example, and leave the secret empty. Claude, Cursor, VS Code and Gemini CLI register by themselves.'
				]
			},
			{
				question: 'How much does it cost?',
				answer: ['The MCP server has no separate charge and works on every plan. {pricing}']
			}
		]
	},
	cta: {
		title: 'Let your AI run your social media',
		text: 'Add the PostMovo MCP link to your assistant and post everywhere by asking.',
		primary: 'Get started',
		secondary: 'See pricing'
	}
};

export type McpMessages = typeof mcp;

export default mcp;
