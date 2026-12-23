// How each AI agent is connected and what it is good at, for its page (`/agents/<slug>`).
// Server-only: a page receives its own agent's entry, so no other page carries these texts.
// The steps, commands and fixes are those of the agent's guide in the docs
// (`apps/docs/content/docs/mcp`); `agent-setup.test.ts` finds every command there.
import { mcpUrl } from '../site';

export interface AgentCode {
	label: string;
	code: string;
}
export interface AgentStep {
	title: string;
	text: string;
	code?: AgentCode;
}
export interface AgentPrompt {
	label: string;
	/** Slugs of the channels the request is about; empty when it is about none in particular. */
	channels: readonly string[];
	title: string;
	text: string;
}
export interface AgentSetup {
	/** What has to be there before the first step. */
	needs: string;
	/** What the reader pastes or runs. The steps call it "above". */
	snippet: AgentCode;
	steps: readonly AgentStep[];
	/** A request that suits the place this agent works in, and its answer. */
	chat: { ask: string; reply: string; channels: readonly [string, string] };
	prompts: readonly AgentPrompt[];
	/** What goes wrong with this agent and what to do about it. */
	fixes: readonly { problem: string; fix: string }[];
	/** Setup guides of its other apps. */
	moreDocs?: readonly { name: string; docs: string }[];
}

const allowAccess = 'Sign in to PostMovo, pick the workspace and choose Allow access.';
const vsCodeEntry = {
	label: '.vscode/mcp.json',
	code: `{
  "servers": {
    "postmovo": {
      "type": "http",
      "url": "${mcpUrl}"
    }
  }
}`
};

const setups = {
	chatgpt: {
		needs: 'You need a ChatGPT account or workspace that allows Developer mode.',
		snippet: { label: 'MCP server URL', code: mcpUrl },
		steps: [
			{
				title: 'Turn on Developer mode',
				text: 'In ChatGPT, open Settings › Security and login and switch on Developer mode.'
			},
			{
				title: 'Create the connection',
				text: 'Open ChatGPT Plugins, select the plus button and name the connection PostMovo.'
			},
			{
				title: 'Enter the address',
				text: 'Paste the URL above, create the connection and look over the tools it finds.'
			},
			{
				title: 'Allow access',
				text: `${allowAccess} Then start a new chat and add PostMovo from the tools menu.`
			}
		],
		chat: {
			ask: 'Show me this week’s schedule and tell me which days are empty.',
			reply:
				'Tuesday and Friday have nothing planned. The other days are covered. Shall I draft something for those two?',
			channels: ['youtube', 'bluesky']
		},
		prompts: [
			{
				label: 'Calendar',
				channels: ['youtube', 'bluesky'],
				title: 'See the week in the chat',
				text: 'Show my PostMovo schedule for this week as an interactive view.'
			},
			{
				label: 'Rewrite',
				channels: ['mastodon', 'discord'],
				title: 'One text, two voices',
				text: 'Turn this paragraph into a Mastodon post and a Discord announcement. Save them as one draft.'
			},
			{
				label: 'Comments',
				channels: ['youtube'],
				title: 'Catch up on comments',
				text: 'List the unread comments on my YouTube channel and suggest a reply to each. Do not send anything.'
			}
		],
		fixes: [
			{
				problem: 'ChatGPT asks for an OAuth client ID',
				fix: 'Enter ChatGPT in the connection’s advanced OAuth settings and leave the secret empty.'
			},
			{
				problem: 'Tools are missing or outdated',
				fix: 'Refresh the connection’s metadata and start a new chat.'
			},
			{
				problem: 'Developer mode is not offered',
				fix: 'In a managed workspace, an administrator decides about connections and write tools.'
			}
		]
	},
	claude: {
		needs: 'You need a Claude account or organization that allows custom connectors.',
		snippet: { label: 'Custom connector URL', code: mcpUrl },
		moreDocs: [{ name: 'Claude Desktop', docs: 'claude-desktop' }],
		steps: [
			{
				title: 'Open the connector settings',
				text: 'In Claude, open Customize › Connectors. Some versions call it Settings › Connectors.'
			},
			{
				title: 'Add a custom connector',
				text: 'Choose Add custom connector, name it PostMovo and paste the URL above. Leave the client ID and secret empty.'
			},
			{ title: 'Connect it', text: `Choose Connect. ${allowAccess}` },
			{
				title: 'Turn it on in a conversation',
				text: 'Switch PostMovo on in the conversation’s connector controls. The desktop and phone apps use the same connector.'
			}
		],
		chat: {
			ask: 'Here are my notes from today’s workshop. Turn them into three posts for Bluesky and Mastodon and save them as drafts.',
			reply:
				'Three drafts are waiting in PostMovo, each with a shorter version for Bluesky. Shall I add them to your queue?',
			channels: ['bluesky', 'mastodon']
		},
		prompts: [
			{
				label: 'Long text',
				channels: ['bluesky', 'mastodon'],
				title: 'Turn a document into posts',
				text: 'Read the attached report and write five posts about it, one idea per post. Save them as drafts.'
			},
			{
				label: 'Week plan',
				channels: ['telegram', 'discord'],
				title: 'Plan the week from your phone',
				text: 'Show me everything scheduled this week and suggest a post for each empty day.'
			},
			{
				label: 'Results',
				channels: ['youtube'],
				title: 'Talk through your numbers',
				text: 'Which of my videos did best last month, and what do they have in common?'
			}
		],
		fixes: [
			{
				problem: 'The connector cannot be added',
				fix: 'An organization owner may have to add or allow it first.'
			},
			{ problem: 'Authorization expired', fix: 'Reconnect from the connector settings.' }
		]
	},
	codex: {
		needs:
			'You need Codex CLI, the IDE extension or the desktop app. On one computer they share this setting.',
		snippet: {
			label: '~/.codex/config.toml',
			code: `[mcp_servers.postmovo]
url = "${mcpUrl}"`
		},
		steps: [
			{
				title: 'Add the server',
				text: 'Put the block above into ~/.codex/config.toml. In the desktop app, open Settings › MCP servers › Add server, choose Streamable HTTP and paste the URL.'
			},
			{
				title: 'Sign in',
				text: 'Run this command and approve access in the browser. In the desktop app, restart and choose Authenticate beside PostMovo.',
				code: { label: 'Terminal', code: 'codex mcp login postmovo' }
			},
			{
				title: 'Check the connection',
				text: 'codex mcp list shows the server. Start a new session and ask for your PostMovo workspaces.'
			}
		],
		chat: {
			ask: 'Read the changelog for 2.4 and write an announcement for our Discord and Mastodon. Save it as a draft.',
			reply:
				'Draft saved. The Discord version lists all four changes; the Mastodon one leads with the new export.',
			channels: ['discord', 'mastodon']
		},
		prompts: [
			{
				label: 'Release notes',
				channels: ['discord', 'mastodon'],
				title: 'Announce a release',
				text: 'Compare the last two tags, pick what users will notice and draft a release post for Discord and Mastodon.'
			},
			{
				label: 'Article',
				channels: ['devto', 'hashnode'],
				title: 'Publish a write-up',
				text: 'Turn docs/caching.md into an article draft for DEV and Hashnode.'
			},
			{
				label: 'Queue check',
				channels: [],
				title: 'Catch a post that is too early',
				text: 'List the posts in this week’s queue that mention a feature we have not released yet. Change nothing.'
			}
		],
		fixes: [
			{
				problem: 'No tools appear',
				fix: 'Check that the address ends in /mcp, then start a new session.'
			},
			{ problem: 'The login expired', fix: 'Run codex mcp login postmovo again.' }
		]
	},
	'claude-code': {
		needs: 'You need Claude Code on your computer.',
		snippet: {
			label: 'Terminal',
			code: `claude mcp add --transport http postmovo ${mcpUrl}`
		},
		steps: [
			{
				title: 'Add PostMovo',
				text: 'Run the command above. Add --scope user to have PostMovo in all your projects.'
			},
			{
				title: 'Sign in',
				text: 'Start Claude Code, run /mcp, choose postmovo and approve access in the browser.'
			},
			{
				title: 'Check the connection',
				text: 'Ask for your PostMovo workspaces, then name one and ask for a review of its queue.'
			}
		],
		chat: {
			ask: 'Look at today’s commits, write a short post about what is new for Bluesky and put it in my queue.',
			reply:
				'Queued for Bluesky, tomorrow at 9:00 AM. I left out the refactoring and wrote about the faster search.',
			channels: ['bluesky', 'mastodon']
		},
		prompts: [
			{
				label: 'Build in public',
				channels: ['bluesky', 'mastodon'],
				title: 'Post what you built',
				text: 'Read this week’s git log and draft one post a day about it for Bluesky and Mastodon.'
			},
			{
				label: 'Batch',
				channels: ['discord', 'telegram'],
				title: 'Schedule from a file',
				text: 'Read posts.md and schedule each entry for Discord and Telegram on the date in its heading.'
			},
			{
				label: 'Failed post',
				channels: [],
				title: 'Find out what went wrong',
				text: 'Look at my last failed post and its events. Tell me which channel refused it and why. Do not retry.'
			}
		],
		fixes: [
			{ problem: 'Authentication expired', fix: 'Run /mcp and reconnect.' },
			{
				problem: 'Two servers have the same name',
				fix: 'Remove one with claude mcp remove postmovo and add it again.'
			}
		]
	},
	cursor: {
		needs: 'You need a version of Cursor that takes remote (Streamable HTTP) MCP servers.',
		snippet: {
			label: '~/.cursor/mcp.json',
			code: `{
  "mcpServers": {
    "postmovo": {
      "url": "${mcpUrl}",
      "auth": {
        "CLIENT_ID": "Cursor"
      }
    }
  }
}`
		},
		steps: [
			{
				title: 'Edit the MCP file',
				text: 'Add the entry above to ~/.cursor/mcp.json for all projects, or to .cursor/mcp.json for one. Keep the CLIENT_ID line: Cursor cannot sign in without it.'
			},
			{
				title: 'Connect and sign in',
				text: 'Restart the Agent window, open Cursor’s MCP settings, connect postmovo and approve access in the browser.'
			},
			{
				title: 'Or use the Cursor CLI',
				text: 'This command opens the same sign-in from a terminal.',
				code: { label: 'Terminal', code: 'agent mcp login postmovo' }
			},
			{
				title: 'Check the connection',
				text: 'Ask Cursor for your PostMovo workspaces, then for this week’s queue.'
			}
		],
		chat: {
			ask: 'We just merged dark mode. Draft a post about it for Bluesky and Discord.',
			reply:
				'Draft saved with a version for each channel: one line for Bluesky, the full list of changes for Discord.',
			channels: ['bluesky', 'discord']
		},
		prompts: [
			{
				label: 'New feature',
				channels: ['bluesky', 'discord'],
				title: 'Post from the diff',
				text: 'Read the diff of this branch and draft a post that explains the change to people who do not code.'
			},
			{
				label: 'Changelog',
				channels: ['telegram', 'mastodon'],
				title: 'Use the changelog twice',
				text: 'Take the newest entry in CHANGELOG.md and schedule it for Telegram and Mastodon on Thursday at 10:00.'
			},
			{
				label: 'Look only',
				channels: [],
				title: 'Read the queue in the editor',
				text: 'Review this week’s queue without changing anything and tell me what is missing.'
			}
		],
		fixes: [
			{
				problem: 'The server shows as disconnected',
				fix: 'Reload the MCP configuration and sign in again.'
			},
			{
				problem: 'Your version of Cursor has no OAuth sign-in',
				fix: 'Send an API key in a header, as the guide shows, and keep the key in an environment variable.'
			}
		]
	},
	'gemini-cli': {
		needs: 'You need Gemini CLI on your computer.',
		snippet: {
			label: '~/.gemini/settings.json',
			code: `{
  "mcpServers": {
    "postmovo": {
      "httpUrl": "${mcpUrl}",
      "oauth": { "enabled": true }
    }
  }
}`
		},
		steps: [
			{
				title: 'Merge the server entry',
				text: 'Add the entry above to ~/.gemini/settings.json. Write httpUrl, not url: Gemini reads url as another kind of server.'
			},
			{
				title: 'Authorize',
				text: 'Restart Gemini CLI, run this command and approve access in the browser.',
				code: { label: 'Gemini CLI', code: '/mcp auth postmovo' }
			},
			{
				title: 'Check the connection',
				text: 'Ask for your PostMovo workspaces, then for the channels of one of them.'
			}
		],
		chat: {
			ask: 'Which of my channels have nothing planned for next week?',
			reply:
				'Mastodon and Telegram are empty. Your other channels have posts in the queue. Shall I draft something for the two?',
			channels: ['mastodon', 'telegram']
		},
		prompts: [
			{
				label: 'Gaps',
				channels: ['mastodon', 'telegram'],
				title: 'Fill the empty days',
				text: 'Find the days without a post next week and draft one for each, based on README.md.'
			},
			{
				label: 'Video',
				channels: ['youtube'],
				title: 'Write the video’s details',
				text: 'Write a title and a description for the video at this link and save it as a YouTube draft.'
			},
			{
				label: 'Readiness',
				channels: ['youtube'],
				title: 'Check before you plan',
				text: 'Check whether my YouTube channel is ready to publish a video. Report each blocker without changing settings.'
			}
		],
		fixes: [
			{ problem: 'The login expired', fix: 'Run /mcp auth postmovo again.' },
			{
				problem: 'The browser cannot get back to Gemini CLI',
				fix: 'The sign-in has to reach the computer Gemini CLI runs on. On a remote shell, use the local bridge from the guide.'
			}
		]
	},
	'github-copilot': {
		needs: 'You need VS Code, signed in to GitHub Copilot.',
		snippet: vsCodeEntry,
		steps: [
			{
				title: 'Sign in to Copilot',
				text: 'Open VS Code and sign in to GitHub Copilot. Copilot uses the editor’s MCP servers.'
			},
			{
				title: 'Add PostMovo to VS Code',
				text: 'Save the entry above in your project, start the server and approve access in the browser.'
			},
			{
				title: 'Turn the tools on',
				text: 'Open Copilot Chat in agent mode and switch the PostMovo tools on.'
			},
			{
				title: 'Check the connection',
				text: 'Ask for your PostMovo workspaces, then name the one you want.'
			}
		],
		chat: {
			ask: 'Prepare a draft about this release for my Discord channel. Leave it unpublished.',
			reply:
				'The draft is in PostMovo under Drafts. I kept it to the three changes your users will see.',
			channels: ['discord', 'mastodon']
		},
		prompts: [
			{
				label: 'Pull request',
				channels: ['bluesky', 'mastodon'],
				title: 'Explain a pull request',
				text: 'Explain what this pull request changes in two sentences and draft it as a post for Bluesky and Mastodon.'
			},
			{
				label: 'Article',
				channels: ['devto'],
				title: 'From README to article',
				text: 'Turn the README into an introduction to the project and save it as a DEV draft.'
			},
			{
				label: 'Queue',
				channels: [],
				title: 'Point out the gaps',
				text: 'Review this week’s queue and point out gaps without changing any posts.'
			}
		],
		fixes: [
			{
				problem: 'Tools are missing',
				fix: 'Check the server’s status in VS Code and switch its tools on for the current chat.'
			},
			{
				problem: 'GitHub’s hosted coding agent has no PostMovo tools',
				fix: 'This setup is for Copilot in VS Code. The hosted agent has an MCP configuration of its own.'
			}
		]
	},
	'vs-code': {
		needs: 'You need VS Code with Copilot agent chat.',
		snippet: vsCodeEntry,
		steps: [
			{
				title: 'Add an HTTP server',
				text: 'Open the Command Palette and run MCP: Add Server. Choose HTTP, paste the PostMovo MCP URL and name the server postmovo.'
			},
			{
				title: 'Choose where it counts',
				text: 'User configuration covers all your projects, workspace configuration only this one. A workspace file looks like the entry above.'
			},
			{
				title: 'Start it and sign in',
				text: 'Start the server from its configuration and approve access in the browser.'
			},
			{
				title: 'Turn the tools on',
				text: 'In agent chat, switch the PostMovo tools on and ask for your workspaces.'
			}
		],
		chat: {
			ask: 'Save the text I selected as a draft for Mastodon and Telegram.',
			reply: 'Saved. Mastodon has a shortened version that fits; Telegram has the full text.',
			channels: ['mastodon', 'telegram']
		},
		prompts: [
			{
				label: 'Markdown',
				channels: ['devto', 'hashnode'],
				title: 'Publish the open file',
				text: 'Save the open Markdown file as an article draft for DEV and Hashnode, with a title and tags.'
			},
			{
				label: 'Ideas',
				channels: [],
				title: 'Park an idea',
				text: 'Save this as an idea: a short video on how we cut the build time in half. Do not create a post.'
			},
			{
				label: 'Exact time',
				channels: ['telegram', 'discord'],
				title: 'Set the hour',
				text: 'Schedule my newest draft for Friday at 10:00 and tell me the saved time for each channel.'
			}
		],
		fixes: [
			{
				problem: 'VS Code ignores the entry',
				fix: 'Its top-level key is servers, not mcpServers as in other editors.'
			},
			{
				problem: 'Tools are missing',
				fix: 'Run MCP: List Servers to see the server’s status and output, then switch the tools on for the chat.'
			}
		]
	},
	grok: {
		needs: 'You need a Grok account with access to custom connectors.',
		snippet: {
			label: 'Grok Build CLI',
			code: `grok mcp add --transport http postmovo ${mcpUrl}`
		},
		steps: [
			{ title: 'Open Grok Connectors', text: 'On the web, go to grok.com/connectors.' },
			{
				title: 'Create a custom connector',
				text: `Choose New Connector › Custom, name it PostMovo and enter ${mcpUrl} as the server URL.`
			},
			{ title: 'Allow access', text: `${allowAccess} Then turn PostMovo on in your conversation.` },
			{
				title: 'Or use Grok Build',
				text: 'Run the command above and complete the sign-in. A connector on the web does not set up the CLI.'
			}
		],
		chat: {
			ask: 'What are people asking under my latest video? Suggest answers.',
			reply:
				'Four questions, two of them about the price. I wrote a reply to each. Shall I send them?',
			channels: ['youtube', 'bluesky']
		},
		prompts: [
			{
				label: 'News',
				channels: ['bluesky', 'mastodon'],
				title: 'Say something about today',
				text: 'Find today’s news about electric bikes, write a short post in our tone and save it as a draft for Bluesky and Mastodon.'
			},
			{
				label: 'Next 24 hours',
				channels: [],
				title: 'Know what goes out',
				text: 'Which posts go out in the next 24 hours, and on which channels?'
			},
			{
				label: 'Shorter',
				channels: ['bluesky'],
				title: 'Make it fit',
				text: 'My newest draft is too long for Bluesky. Shorten that version and leave the other channels as they are.'
			}
		],
		fixes: [
			{
				problem: 'Custom connectors are not offered',
				fix: 'Check that your Grok account has access to them.'
			},
			{ problem: 'Authorization expired', fix: 'Reconnect the connector.' }
		]
	},
	'grok-bot': {
		needs: 'You need the Grok Bot app with an eligible account, and a read-only PostMovo API key.',
		snippet: {
			label: 'First message to the Bot',
			code: 'List my PostMovo workspaces using the configured secure credential. Do not create or change anything.'
		},
		steps: [
			{
				title: 'Create the profile',
				text: 'Choose New › Create new Bot, open Edit Profile and paste the name, label and description from the guide’s prompt kit.'
			},
			{
				title: 'Save the API skill',
				text: 'Paste the skill from the prompt kit into the conversation and ask the Bot to save it as a skill.'
			},
			{
				title: 'Add your key',
				text: 'In PostMovo, open Settings › API and create a read-only key for this workspace with an expiration. Enter it in a secure credential field, never in the chat.'
			},
			{
				title: 'Check the connection',
				text: 'Send the message above. For a weekly review, save the routine from the kit; it only reads.'
			}
		],
		chat: {
			ask: 'Review my PostMovo schedule for this week. Do not change anything.',
			reply:
				'Nine posts are planned. One YouTube video has no description yet, and Sunday is empty.',
			channels: ['youtube', 'discord']
		},
		prompts: [
			{
				label: 'Routine',
				channels: [],
				title: 'A review every Monday',
				text: 'Every Monday at 09:00, sum up the upcoming posts, failed deliveries and channels that need attention. Never change anything.'
			},
			{
				label: 'Draft',
				channels: ['discord', 'telegram'],
				title: 'Prepare, but do not publish',
				text: 'Write a draft about our summer hours for Discord and Telegram. Leave it unscheduled.'
			},
			{
				label: 'Numbers',
				channels: ['youtube'],
				title: 'Last week in five lines',
				text: 'Sum up the last seven days of analytics in five lines, with links to the best posts.'
			}
		],
		fixes: [
			{
				problem: 'The Bot gets 401 or 403',
				fix: 'Check the key’s access level, workspace and expiration under Settings › API. Do not widen its access to get rid of the error.'
			},
			{
				problem: 'The Bot asks you to paste the key',
				fix: 'Stop, and use a secure credential field or a secret request instead.'
			}
		]
	},
	openclaw: {
		needs: 'You need OpenClaw on the machine that runs your agent.',
		snippet: {
			label: 'Terminal',
			code: `openclaw mcp set postmovo \\
  '{"url":"${mcpUrl}","transport":"streamable-http","auth":"oauth"}'`
		},
		steps: [
			{ title: 'Register the server', text: 'Run the command above where your agent runs.' },
			{
				title: 'Sign in',
				text: 'Follow the instructions OpenClaw prints and approve access in the browser.',
				code: { label: 'Terminal', code: 'openclaw mcp login postmovo' }
			},
			{
				title: 'Check the connection',
				text: 'Run this command. Then restart the agent or gateway, so that it sees the new tools, and message it.',
				code: { label: 'Terminal', code: 'openclaw mcp doctor --probe' }
			}
		],
		chat: {
			ask: 'Tell our Telegram and Discord channels that we close at 3 today.',
			reply:
				'Here is the text: “We close at 3 PM today. See you tomorrow!” Shall I publish it on both now?',
			channels: ['telegram', 'discord']
		},
		prompts: [
			{
				label: 'Every morning',
				channels: [],
				title: 'Start with a report',
				text: 'Every morning at 8:00, tell me what goes out today and what failed yesterday.'
			},
			{
				label: 'Ideas',
				channels: [],
				title: 'Keep a thought',
				text: 'Save this as an idea in PostMovo: show how we pack an order.'
			},
			{
				label: 'On the move',
				channels: ['telegram', 'bluesky'],
				title: 'Move a post by message',
				text: 'Move tomorrow’s post for Telegram and Bluesky to Thursday at the same time.'
			}
		],
		fixes: [
			{
				problem: 'openclaw mcp set is not available',
				fix: 'Compare your OpenClaw version with its current CLI guide.'
			},
			{
				problem: 'The authorization expired',
				fix: 'Run openclaw mcp login postmovo again. For a remote gateway, do it on the host that stores the gateway’s configuration.'
			}
		]
	},
	hermes: {
		needs:
			'You need Hermes. Its desktop app, CLI and messaging gateway must read the same configuration.',
		snippet: {
			label: '~/.hermes/config.yaml',
			code: `mcp_servers:
  postmovo:
    url: "${mcpUrl}"
    auth: oauth`
		},
		steps: [
			{ title: 'Merge the server entry', text: 'Add the entry above to ~/.hermes/config.yaml.' },
			{
				title: 'Sign in and test',
				text: 'The first command opens the sign-in in the browser, the second tries the connection.',
				code: { label: 'Terminal', code: 'hermes mcp login postmovo\nhermes mcp test postmovo' }
			},
			{
				title: 'Reload the tools',
				text: 'Restart the agent session or use /reload-mcp, then ask for your PostMovo workspaces.'
			}
		],
		chat: {
			ask: 'Plan three posts for tomorrow from the notes I sent you this week, for Discord and Bluesky.',
			reply: 'Three drafts are ready. I suggest 9:00, 13:00 and 18:00. Say go and I schedule them.',
			channels: ['discord', 'bluesky']
		},
		prompts: [
			{
				label: 'Links',
				channels: ['bluesky'],
				title: 'Post what you send it',
				text: 'Take the three links I sent you today and add one post about each to my Bluesky queue.'
			},
			{
				label: 'Watch',
				channels: [],
				title: 'Hear about failures',
				text: 'Check my PostMovo posts every evening and message me if one failed, with the reason.'
			},
			{
				label: 'Replies',
				channels: ['mastodon'],
				title: 'Answer in your own voice',
				text: 'List the new comments on Mastodon, write a reply to each in my tone and wait for my OK.'
			}
		],
		fixes: [
			{
				problem: 'Hermes does not see the tools',
				fix: 'Run hermes mcp test postmovo again and check that the server is enabled.'
			},
			{
				problem: 'The gateway finds no sign-in',
				fix: 'Sign in as the operating-system user that runs the gateway.'
			},
			{
				problem: 'Sign-in fails over SSH',
				fix: 'Follow Hermes’ remote OAuth guide to finish the step in the browser.'
			}
		]
	},
	opencode: {
		needs: 'You need OpenCode on your computer.',
		snippet: {
			label: 'opencode.json',
			code: `{
  "mcp": {
    "postmovo": {
      "type": "remote",
      "url": "${mcpUrl}"
    }
  }
}`
		},
		steps: [
			{
				title: 'Merge the server entry',
				text: 'Add the entry above to your OpenCode configuration, such as opencode.json. The server’s name stands directly under mcp.'
			},
			{
				title: 'Sign in',
				text: 'The first command opens the sign-in in the browser, the second lists the server.',
				code: { label: 'Terminal', code: 'opencode mcp auth postmovo\nopencode mcp list' }
			},
			{
				title: 'Check the connection',
				text: 'Start a session and ask for your PostMovo workspaces, then for the queue of one of them.'
			}
		],
		chat: {
			ask: 'Write a thread about our new plugin API for Bluesky, one post per idea, and save it as a draft.',
			reply: 'Saved as a thread of four posts. The last one links to the documentation.',
			channels: ['bluesky', 'mastodon']
		},
		prompts: [
			{
				label: 'Thread',
				channels: ['bluesky', 'mastodon'],
				title: 'Explain it in a thread',
				text: 'Turn docs/plugins.md into a thread of five short posts for Bluesky and Mastodon. Save it as a draft.'
			},
			{
				label: 'Open source',
				channels: ['discord', 'lemmy'],
				title: 'Call for testers',
				text: 'Draft a call for beta testers, with one version for Discord and one for our Lemmy community.'
			},
			{
				label: 'Tidy up',
				channels: [],
				title: 'Go through old drafts',
				text: 'List my drafts that are older than a month and say which ones are out of date. Delete nothing.'
			}
		],
		fixes: [
			{
				problem: 'Authentication fails',
				fix: 'Run opencode mcp debug postmovo to see why.'
			},
			{ problem: 'The login expired', fix: 'Run opencode mcp auth postmovo again.' }
		]
	},
	perplexity: {
		needs: 'You need a Perplexity account that offers custom remote connectors.',
		snippet: { label: 'Remote connector URL', code: mcpUrl },
		steps: [
			{ title: 'Open the connector settings', text: 'Open Account Settings › Connectors.' },
			{
				title: 'Add a remote connector',
				text: 'Add a Custom connector, choose Remote, name it PostMovo and paste the URL above.'
			},
			{ title: 'Sign in with OAuth', text: `Select OAuth. ${allowAccess}` },
			{
				title: 'Turn it on',
				text: 'Switch the connector on for your conversation and ask for your PostMovo workspaces.'
			}
		],
		chat: {
			ask: 'Find three recent studies on remote work and draft a post about each, with its source.',
			reply: 'Three drafts are ready for Bluesky and Mastodon. Each one links to its study.',
			channels: ['bluesky', 'mastodon']
		},
		prompts: [
			{
				label: 'Fact check',
				channels: [],
				title: 'Check before it goes out',
				text: 'Check the facts in this week’s scheduled posts and list what you cannot confirm. Do not change anything.'
			},
			{
				label: 'Topics',
				channels: ['youtube'],
				title: 'Find the next video',
				text: 'What do people ask about home espresso right now? Save five video ideas in PostMovo.'
			},
			{
				label: 'Summary',
				channels: ['telegram', 'discord'],
				title: 'A digest for your readers',
				text: 'Sum up this week’s news in our field in five lines with links, and save it as a draft for Telegram and Discord.'
			}
		],
		fixes: [
			{
				problem: 'There is no custom connector option',
				fix: 'Check that your account offers custom remote connectors. In an organization, an administrator may decide.'
			},
			{
				problem: 'The tools are not in the chat',
				fix: 'Switch the connector on for this conversation.'
			}
		]
	},
	devin: {
		needs: 'You need permission to configure integrations for your Devin organization.',
		snippet: { label: 'HTTP MCP server', code: mcpUrl },
		steps: [
			{
				title: 'Add your own server',
				text: 'Open Settings › MCP Marketplace › Add Your Own.'
			},
			{
				title: 'Enter the connection',
				text: 'Name the server PostMovo, select HTTP and paste the URL above.'
			},
			{
				title: 'Choose OAuth',
				text: 'Select OAuth, save and start a session. Approve access on the PostMovo page when Devin asks.'
			},
			{
				title: 'Check the connection',
				text: 'Ask for your PostMovo workspaces, then for the scheduled posts of one of them.'
			}
		],
		chat: {
			ask: 'When the release is done, prepare a draft about it. Leave it unpublished.',
			reply:
				'Release 3.1 is out. The draft is in PostMovo, with one version for Discord and one for Mastodon.',
			channels: ['discord', 'mastodon']
		},
		prompts: [
			{
				label: 'Weekly',
				channels: ['mastodon', 'bluesky'],
				title: 'Sum up the merged work',
				text: 'Collect this week’s merged pull requests and draft one summary post for Friday.'
			},
			{
				label: 'Outage',
				channels: ['discord', 'telegram'],
				title: 'Say what happened',
				text: 'Write a short, plain post about today’s outage for Discord and Telegram. Save it as a draft.'
			},
			{
				label: 'Migration',
				channels: ['devto'],
				title: 'Write down how it was done',
				text: 'Describe the migration you just finished as a DEV article and save it as a draft.'
			}
		],
		fixes: [
			{
				problem: 'The server shows as disconnected',
				fix: 'Check its HTTP transport, status and authorization in the MCP settings.'
			},
			{
				problem: 'The session shows Devin’s own tools',
				fix: 'Devin’s own MCP server is for other clients. The address you enter here has to be PostMovo’s.'
			}
		]
	},
	antigravity: {
		needs:
			'You need Antigravity. It starts MCP servers as local commands, so PostMovo’s small bridge runs on your computer.',
		snippet: {
			label: 'MCP config',
			code: `{
  "mcpServers": {
    "postmovo": {
      "command": "postmovo-mcp",
      "args": ["--profile", "postmovo"]
    }
  }
}`
		},
		steps: [
			{
				title: 'Install the bridge and sign in',
				text: 'On Windows, the guide has a PowerShell command for the first line.',
				code: {
					label: 'Terminal',
					code: 'curl -fsSL https://postmovo.com/install.sh | sh\npostmovo --profile postmovo auth login'
				}
			},
			{
				title: 'Open the MCP configuration',
				text: 'Open Settings › Customizations › Open MCP Config, or MCP Servers › Manage › View raw config in the IDE.'
			},
			{
				title: 'Merge the entry',
				text: 'Add the entry above, save the file and refresh the MCP servers.'
			},
			{
				title: 'Check the connection',
				text: 'Ask for your PostMovo workspaces, then for the queue of one of them.'
			}
		],
		chat: {
			ask: 'The landing page is live. Draft a launch post with the link for Bluesky and Discord.',
			reply:
				'Saved as one draft: a short version for Bluesky and one with the feature list for Discord.',
			channels: ['bluesky', 'discord']
		},
		prompts: [
			{
				label: 'Milestones',
				channels: ['mastodon', 'bluesky'],
				title: 'From plan to posts',
				text: 'Turn each milestone in the plan into a post and save them as drafts in the order we ship them.'
			},
			{
				label: 'Look only',
				channels: [],
				title: 'See what is planned',
				text: 'List this week’s queue for my workspace without making changes.'
			},
			{
				label: 'Feedback',
				channels: ['youtube'],
				title: 'Read what users say',
				text: 'Go through the new comments under our demo video and list the bugs people report.'
			}
		],
		fixes: [
			{
				problem: 'Antigravity cannot find the command',
				fix: 'Enter the full path that command -v postmovo-mcp prints.'
			},
			{
				problem: 'Authentication fails',
				fix: 'Sign in again with the same profile, as the computer user who runs the bridge.'
			}
		]
	}
} satisfies Record<string, AgentSetup>;

/** Each agent's setup by its slug. */
export const agentSetups: ReadonlyMap<string, AgentSetup> = new Map(Object.entries(setups));
