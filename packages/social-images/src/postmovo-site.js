// PostMovo public site catalogue: the AI agents, channels, news and blog posts its pages list.
// Marketing pages render from it and the route manifest builds their titles and sitemap entries
// from it, so a page and its metadata cannot drift apart.

export const postmovoMcpUrl = "https://app.postmovo.com/mcp";
export const postmovoDocsUrl = "https://postmovo.com/docs";

/** Search results cut a longer title off: 60 Latin letters, or half as many full-width characters. */
export const postmovoTitleLimit = 60;
const brandSuffix = / - PostMovo(?: blog)?$/u;
const fullWidth = /[\u1100-\u11ff\u2e80-\u9fff\uac00-\ud7af\uf900-\ufaff\uff00-\uffef]/u;

/** How wide a text is in a search result: a Chinese, Japanese or Korean character counts as two. */
export const postmovoTextWidth = (text) =>
  [...text].reduce((width, character) => width + (fullWidth.test(character) ? 2 : 1), 0);

/** A page title without the brand at its end, as link previews show it beside the site name. */
export const postmovoTitleWithoutBrand = (title) => title.replace(brandSuffix, "");

/** A title that would pass the limit gives up the brand at its end; the words about the page stay. */
export const postmovoFitTitle = (title) =>
  postmovoTextWidth(title) > postmovoTitleLimit ? postmovoTitleWithoutBrand(title) : title;

/**
 * AI clients with a maintained setup guide in the docs (`/docs/mcp/<docs>`).
 * `surface` says where the connection is made; `snippet` is what the reader pastes or runs.
 */
export const postmovoAgents = [
  {
    slug: "chatgpt",
    name: "ChatGPT",
    icon: "chatgpt",
    mono: true,
    accent: "#10A37F",
    kind: "Chat assistant",
    surface: "Custom connector in ChatGPT",
    docs: "chatgpt",
    tagline: "Draft, schedule and publish from a ChatGPT conversation.",
    snippet: { label: "MCP server URL", lang: "text", code: postmovoMcpUrl },
    steps: [
      "Turn on Developer mode under Settings › Security and login, then create a connection in ChatGPT Plugins.",
      "Paste the PostMovo MCP URL. If ChatGPT asks for an OAuth client ID, enter ChatGPT and leave the secret empty.",
      "Sign in to PostMovo, pick a workspace and choose read-only or full access.",
    ],
  },
  {
    slug: "claude",
    name: "Claude",
    icon: "claude",
    accent: "#D97757",
    kind: "Chat assistant",
    surface: "Custom connector in Claude",
    docs: "claude",
    tagline: "Plan and schedule posts by asking Claude on the web, desktop or phone.",
    snippet: { label: "Custom connector URL", lang: "text", code: postmovoMcpUrl },
    steps: [
      "Open Customize › Connectors in Claude and choose Add custom connector.",
      "Name it PostMovo and paste the MCP URL. Leave the client ID and secret empty.",
      "Sign in to PostMovo and choose read-only or full access.",
    ],
  },
  {
    slug: "claude-desktop",
    name: "Claude Desktop",
    icon: "claude",
    accent: "#C4673F",
    kind: "Desktop app",
    surface: "Connector or local bridge",
    docs: "claude-desktop",
    tagline: "Use your Claude connector in the desktop app, or run the local bridge.",
    snippet: {
      label: "claude_desktop_config.json (local bridge)",
      lang: "json",
      code: `{
  "mcpServers": {
    "postmovo": {
      "command": "openpost-mcp",
      "args": ["--profile", "local"]
    }
  }
}`,
    },
    steps: [
      "Add the PostMovo custom connector in your Claude account settings; it appears in Claude Desktop too.",
      "Or install the local bridge and merge the entry above into Claude Desktop's config file.",
      "Restart Claude Desktop and ask it to list your PostMovo workspaces.",
    ],
  },
  {
    slug: "claude-code",
    name: "Claude Code",
    icon: "claude",
    accent: "#E0875F",
    kind: "Terminal agent",
    surface: "One terminal command",
    docs: "claude-code",
    tagline: "Schedule a week of posts without leaving your terminal.",
    snippet: {
      label: "Terminal",
      lang: "sh",
      code: `claude mcp add --transport http --scope user postmovo ${postmovoMcpUrl}`,
    },
    steps: [
      "Run the command above. User scope makes PostMovo available in every project.",
      "Run /mcp in Claude Code and sign in to PostMovo in the browser tab that opens.",
      "Ask Claude Code to list your channels, then to draft or schedule.",
    ],
  },
  {
    slug: "codex",
    name: "Codex",
    icon: "codex",
    accent: "#5B6CFF",
    kind: "Coding agent",
    surface: "Remote MCP in config.toml",
    docs: "codex",
    tagline: "Let Codex turn release notes into scheduled posts.",
    snippet: {
      label: "~/.codex/config.toml",
      lang: "toml",
      code: `[mcp_servers.postmovo]
url = "${postmovoMcpUrl}"`,
    },
    steps: [
      "Add the server block above to your Codex configuration.",
      "Run codex mcp login postmovo and approve access in the browser.",
      "Start a session and ask Codex to list your PostMovo channels.",
    ],
  },
  {
    slug: "cursor",
    name: "Cursor",
    icon: "cursor",
    mono: true,
    accent: "#8B93A7",
    kind: "Code editor",
    surface: "mcp.json in Cursor",
    docs: "cursor",
    tagline: "Announce what you just shipped from the editor you shipped it in.",
    snippet: {
      label: "~/.cursor/mcp.json",
      lang: "json",
      code: `{
  "mcpServers": {
    "postmovo": {
      "url": "${postmovoMcpUrl}",
      "auth": { "CLIENT_ID": "Cursor" }
    }
  }
}`,
    },
    steps: [
      "Add the entry above to ~/.cursor/mcp.json, or .cursor/mcp.json for one project.",
      "Connect the server in Cursor's MCP settings and sign in to PostMovo.",
      "Ask the agent to list your channels, then to draft a post.",
    ],
  },
  {
    slug: "gemini-cli",
    name: "Gemini CLI",
    icon: "gemini",
    accent: "#4C8DF6",
    kind: "Terminal agent",
    surface: "settings.json in Gemini CLI",
    docs: "gemini-cli",
    tagline: "Review and prepare posts from Gemini in your terminal.",
    snippet: {
      label: "~/.gemini/settings.json",
      lang: "json",
      code: `{
  "mcpServers": {
    "postmovo": {
      "httpUrl": "${postmovoMcpUrl}"
    }
  }
}`,
    },
    steps: [
      "Merge the entry above into your Gemini CLI settings. Use httpUrl, not url.",
      "Run /mcp auth postmovo and approve access in the browser.",
      "Ask Gemini to list your PostMovo workspaces.",
    ],
  },
  {
    slug: "github-copilot",
    name: "GitHub Copilot",
    icon: "github-copilot",
    mono: true,
    accent: "#8957E5",
    kind: "Agent chat in VS Code",
    surface: "MCP server in VS Code",
    docs: "github-copilot",
    tagline: "Ask Copilot agent chat to write and queue the launch post.",
    snippet: {
      label: ".vscode/mcp.json",
      lang: "json",
      code: `{
  "servers": {
    "postmovo": {
      "type": "http",
      "url": "${postmovoMcpUrl}"
    }
  }
}`,
    },
    steps: [
      "Sign in to Copilot in VS Code and add PostMovo as an HTTP MCP server.",
      "Start the server and sign in to PostMovo.",
      "Enable the PostMovo tools in agent chat and ask for your channels.",
    ],
  },
  {
    slug: "vs-code",
    name: "VS Code",
    icon: "vscode",
    accent: "#2F9BF0",
    kind: "Code editor",
    surface: "MCP: Add Server",
    docs: "vs-code",
    tagline: "Use PostMovo tools in VS Code agent chat.",
    snippet: {
      label: ".vscode/mcp.json",
      lang: "json",
      code: `{
  "servers": {
    "postmovo": {
      "type": "http",
      "url": "${postmovoMcpUrl}"
    }
  }
}`,
    },
    steps: [
      "Run MCP: Add Server, choose HTTP and paste the PostMovo MCP URL.",
      "Start the server from its configuration and sign in to PostMovo.",
      "Enable the PostMovo tools in agent chat and ask for your channels.",
    ],
  },
  {
    slug: "grok",
    name: "Grok",
    icon: "grok",
    mono: true,
    accent: "#9AA3B5",
    kind: "Chat assistant",
    surface: "Custom connector or Grok Build CLI",
    docs: "grok",
    tagline: "Add PostMovo to Grok on the web or in Grok Build.",
    snippet: {
      label: "Grok Build CLI",
      lang: "sh",
      code: `grok mcp add --transport http postmovo ${postmovoMcpUrl}`,
    },
    steps: [
      "On the web, open Grok Connectors and create a custom connector with the PostMovo MCP URL.",
      "In Grok Build, run the command above instead.",
      "Sign in to PostMovo and ask Grok to list your workspaces.",
    ],
  },
  {
    slug: "grok-bot",
    name: "Grok Bot",
    icon: "grok",
    mono: true,
    accent: "#B4BCCB",
    kind: "Bot with routines",
    surface: "HTTP API skill",
    docs: "grok-bot",
    tagline: "A Grok Bot that reviews your schedule every week and prepares drafts.",
    snippet: {
      label: "First message to the Bot",
      lang: "text",
      code: "List my PostMovo workspaces using the configured secure credential. Do not create or change anything.",
    },
    steps: [
      "Create a Bot and save the PostMovo API skill from the setup guide.",
      "Create an expiring developer token in PostMovo and enter it as a secure credential, never in chat.",
      "Ask the Bot to review your schedule; add a weekly routine if you like.",
    ],
  },
  {
    slug: "openclaw",
    name: "OpenClaw",
    icon: "openclaw",
    accent: "#E5484D",
    kind: "Always-on agent",
    surface: "openclaw mcp",
    docs: "openclaw",
    tagline: "Message your OpenClaw agent and let it schedule across every channel.",
    snippet: {
      label: "Terminal",
      lang: "sh",
      code: `openclaw mcp set postmovo \\
  '{"url":"${postmovoMcpUrl}","transport":"streamable-http","auth":"oauth"}'
openclaw mcp login postmovo`,
    },
    steps: [
      "Register PostMovo with openclaw mcp set, as above.",
      "Run openclaw mcp login postmovo and approve access in the browser.",
      "Check it with openclaw mcp doctor --probe, then message your agent.",
    ],
  },
  {
    slug: "hermes",
    name: "Hermes Agent",
    icon: "hermes",
    iconExt: "png",
    accent: "#7C4DFF",
    kind: "Always-on agent",
    surface: "OAuth MCP server",
    docs: "hermes",
    tagline: "Send Hermes a message from Telegram and it plans and schedules the posts.",
    snippet: {
      label: "Hermes config",
      lang: "yaml",
      code: `mcp_servers:
  postmovo:
    url: "${postmovoMcpUrl}"
    auth: oauth`,
    },
    steps: [
      "Merge the server entry above into your Hermes configuration.",
      "Run hermes mcp login postmovo, then hermes mcp test postmovo.",
      "Message Hermes and ask it to list your PostMovo channels.",
    ],
  },
  {
    slug: "opencode",
    name: "OpenCode",
    icon: "opencode",
    mono: true,
    accent: "#A1A8B8",
    kind: "Terminal agent",
    surface: "opencode.json",
    docs: "opencode",
    tagline: "Schedule posts from OpenCode sessions in your terminal.",
    snippet: {
      label: "opencode.json",
      lang: "json",
      code: `{
  "mcp": {
    "postmovo": {
      "type": "remote",
      "url": "${postmovoMcpUrl}"
    }
  }
}`,
    },
    steps: [
      "Merge the entry above into your OpenCode configuration.",
      "Run opencode mcp auth postmovo and approve access.",
      "Start a session and ask OpenCode to list your workspaces.",
    ],
  },
  {
    slug: "perplexity",
    name: "Perplexity",
    icon: "perplexity",
    accent: "#20B8CD",
    kind: "Answer engine",
    surface: "Remote connector",
    docs: "perplexity",
    tagline: "Research a topic in Perplexity and schedule the posts in the same thread.",
    snippet: { label: "Remote connector URL", lang: "text", code: postmovoMcpUrl },
    steps: [
      "Open Account Settings › Connectors and add a custom remote connector.",
      "Name it PostMovo, paste the MCP URL and choose OAuth.",
      "Enable the connector in a conversation and ask for your schedule.",
    ],
  },
  {
    slug: "devin",
    name: "Devin",
    icon: "devin",
    mono: true,
    accent: "#3DD6C6",
    kind: "Software agent",
    surface: "MCP Marketplace",
    docs: "devin",
    tagline: "Have Devin write the release post when it finishes the release.",
    snippet: { label: "HTTP MCP server", lang: "text", code: postmovoMcpUrl },
    steps: [
      "Open Settings › MCP Marketplace › Add Your Own.",
      "Name it PostMovo, choose HTTP transport and paste the MCP URL.",
      "Choose OAuth, save, and sign in when the session starts.",
    ],
  },
  {
    slug: "antigravity",
    name: "Antigravity",
    icon: "antigravity",
    accent: "#4285F4",
    kind: "Agent IDE",
    surface: "Local bridge",
    docs: "antigravity",
    tagline: "Use PostMovo from Antigravity through the local bridge.",
    snippet: {
      label: "MCP config",
      lang: "json",
      code: `{
  "mcpServers": {
    "postmovo": {
      "command": "openpost-mcp",
      "args": ["--profile", "local"]
    }
  }
}`,
    },
    steps: [
      "Install the local bridge and sign in with the local profile.",
      "Open Settings › Customizations › Open MCP Config and merge the entry above.",
      "Refresh the MCP servers and ask for your PostMovo workspaces.",
    ],
  },
];

/**
 * Networks customers can connect (the app's `channel-networks.ts`). `live` marks the ones open
 * today; the others open as each network approves our app.
 */
export const postmovoChannels = [
  {
    slug: "facebook",
    name: "Facebook",
    color: "#1877F2",
    formats: "Posts, Reels & Stories",
    community: true,
    insights: true,
  },
  {
    slug: "instagram",
    name: "Instagram",
    color: "#E1306C",
    formats: "Posts, Reels, Carousels & Stories",
    community: true,
    insights: true,
  },
  {
    slug: "threads",
    name: "Threads",
    color: "#101010",
    formats: "Posts, Threads & Carousels",
    community: true,
    insights: true,
  },
  {
    slug: "linkedin",
    name: "LinkedIn",
    color: "#0A66C2",
    formats: "Posts, Documents & Polls",
    community: true,
    insights: true,
  },
  {
    slug: "bluesky",
    name: "Bluesky",
    color: "#1185FE",
    formats: "Posts, Threads & Videos",
    community: true,
    insights: true,
  },
  {
    slug: "x",
    name: "X",
    color: "#101010",
    formats: "Posts, Threads & Polls",
    community: true,
    insights: true,
  },
  {
    slug: "tiktok",
    name: "TikTok",
    color: "#101010",
    formats: "Videos & Photo Carousels",
    community: false,
    insights: true,
  },
  {
    slug: "youtube",
    name: "YouTube",
    color: "#FF0000",
    formats: "Videos & Shorts",
    community: true,
    insights: true,
    live: true,
  },
  {
    slug: "googlebusiness",
    name: "Google Business Profile",
    short: "Google Business",
    color: "#4285F4",
    formats: "Updates, Offers & Events",
    community: false,
    insights: true,
  },
  {
    slug: "pinterest",
    name: "Pinterest",
    color: "#E60023",
    formats: "Pins & Video Pins",
    community: false,
    insights: true,
  },
  {
    slug: "mastodon",
    name: "Mastodon",
    color: "#6364FF",
    formats: "Posts & Threads",
    community: true,
    insights: true,
  },
  {
    slug: "discord",
    name: "Discord",
    color: "#5865F2",
    formats: "Channel Announcements",
    community: false,
    insights: false,
    live: true,
  },
  {
    slug: "telegram",
    name: "Telegram",
    color: "#26A5E4",
    formats: "Channel Posts",
    community: false,
    insights: false,
    live: true,
  },
];

/**
 * Product areas with a page at `/features/<slug>`, in menu order. `name` and `menu` are the
 * navigation label and its one-line description; `title` and `description` are the page's search
 * title and summary. The page copy lives in
 * `apps/marketing/src/routes/_postmovo/i18n/messages/en/features.ts`; the menu label, the title and
 * the summary are repeated in that folder's `shell.ts` and `pages.ts`, where a test keeps them equal.
 */
export const postmovoFeatures = [
  {
    slug: "publish",
    name: "Publish",
    menu: "Plan and schedule posts on a drag-and-drop calendar",
    title: "Social media calendar and post scheduler",
    description:
      "Plan a week of posts on a drag-and-drop calendar, give each channel its own queue and posting times, and publish to every network from one place.",
  },
  {
    slug: "create",
    name: "Create",
    menu: "Collect ideas on a board and turn them into posts",
    title: "Content ideas board for social media",
    description:
      "Save post ideas on a board, tag them, reuse templates and turn the best ideas into a version for each channel when you are ready.",
  },
  {
    slug: "community",
    name: "Community",
    menu: "Answer comments from your channels in one inbox",
    title: "Social media inbox for comments",
    description:
      "Read and answer comments from your channels in one inbox, with saved replies for the questions you get every week, so no question waits for days.",
  },
  {
    slug: "insights",
    name: "Insights",
    menu: "See which posts and channels work best",
    title: "Social media analytics and reports",
    description:
      "See views, engagement, followers and watch time for your channels, sort posts to find what worked, and export a PDF or Markdown report.",
  },
  {
    slug: "collaborate",
    name: "Collaborate",
    menu: "Invite your team and approve posts before they go out",
    title: "Social media collaboration and approvals",
    description:
      "Invite your team, choose who writes and who approves, and review every post before it goes out, in one shared workspace.",
  },
];

/** Product updates, newest first. Each body is `apps/marketing/src/routes/_postmovo/content/news/<slug>.md`. */
export const postmovoNews = [
  {
    slug: "discord-telegram-and-media-library",
    cover: "news-1",
    title: "Discord, Telegram and a shared media library",
    date: "2026-12-20",
    updated: "2026-12-21",
    summary:
      "Post to Discord and Telegram channels, keep every image and video in one library, and shorten links before you post them.",
  },
  {
    slug: "delete-from-network-and-reconnect",
    cover: "news-2",
    title: "Delete a sent post from its network, plus reconnect alerts",
    date: "2026-12-20",
    updated: "2026-12-21",
    summary:
      "Remove a published post from the network without leaving PostMovo, and see right away when a channel's sign-in stops working.",
  },
  {
    slug: "insights-and-community",
    cover: "news-3",
    title: "Insights, Community and a Home scorecard",
    date: "2026-12-19",
    updated: "2026-12-21",
    summary:
      "See what each post did in Insights, answer comments from one Community inbox, and track your posting streak and goal from Home.",
  },
  {
    slug: "calendar-drag-and-queues",
    cover: "news-4",
    title: "A calendar you can drag, and a queue for every channel",
    date: "2026-12-19",
    updated: "2026-12-21",
    summary:
      "Drag a post to a new time on the week grid, give each channel its own posting slots, and pause a queue when you need to.",
  },
  {
    slug: "mcp-for-claude-chatgpt-cursor",
    cover: "news-5",
    title: "Connect Claude, ChatGPT, Cursor and VS Code over MCP",
    date: "2026-12-18",
    updated: "2026-12-21",
    summary:
      "One MCP URL and a browser sign-in let your AI assistant read your schedule, draft posts and publish when you say so.",
  },
];

/**
 * Pen names the blog and news are published under, each with an illustrated avatar at
 * `assets/marketing/postmovo/authors/<slug>.webp`. They are bylines of the PostMovo team, not
 * real people, and every article says so beside the name.
 */
export const postmovoAuthors = [
  { slug: "maya-lindqvist", name: "Maya Lindqvist" },
  { slug: "daniel-okafor", name: "Daniel Okafor" },
  { slug: "sofia-marchetti", name: "Sofia Marchetti" },
  { slug: "kenji-watanabe", name: "Kenji Watanabe" },
  { slug: "priya-nair", name: "Priya Nair" },
  { slug: "lucas-ferreira", name: "Lucas Ferreira" },
  { slug: "hannah-becker", name: "Hannah Becker" },
  { slug: "omar-haddad", name: "Omar Haddad" },
  { slug: "chloe-tremblay", name: "Chloe Tremblay" },
  { slug: "tomasz-kowalski", name: "Tomasz Kowalski" },
  { slug: "aisha-rahman", name: "Aisha Rahman" },
  { slug: "ethan-brooks", name: "Ethan Brooks" },
  { slug: "mei-lin-chen", name: "Mei Lin Chen" },
  { slug: "mateo-alvarez", name: "Mateo Alvarez" },
  { slug: "nora-eriksen", name: "Nora Eriksen" },
  { slug: "kwame-mensah", name: "Kwame Mensah" },
  { slug: "elena-petrova", name: "Elena Petrova" },
  { slug: "arjun-mehta", name: "Arjun Mehta" },
  { slug: "zoe-papadakis", name: "Zoe Papadakis" },
  { slug: "liam-oconnor", name: "Liam O'Connor" },
];

/**
 * The pen name of a post or news item. An `author` slug on the item wins; otherwise the item's
 * slug picks one, so the choice looks random and stays the same after the post is out.
 */
export function postmovoAuthorFor(item) {
  const named = postmovoAuthors.find((author) => author.slug === item.author);
  if (named) return named;
  let hash = 0;
  for (const character of item.slug) hash = (hash * 31 + character.codePointAt(0)) % 2147483647;
  return postmovoAuthors[hash % postmovoAuthors.length];
}

/**
 * Blog topics, in the order the blog lists them. A post names its topics by slug; the first one
 * is its category, shown on its card and in its breadcrumb. `nav` topics sit in the blog's bar.
 */
export const postmovoTopics = [
  {
    slug: "ai-agents",
    name: "AI agents",
    color: "#c084fc",
    nav: true,
    title: "AI agents for social media",
    description:
      "How to let Claude, ChatGPT and other AI agents draft, schedule and publish your social media posts while you keep the final say.",
  },
  {
    slug: "social-media-marketing",
    name: "Social media marketing",
    color: "#60a5fa",
    nav: true,
    title: "Social media marketing",
    description:
      "Practical guides to planning posts, writing a version for each network and keeping a schedule you can sustain.",
  },
  {
    slug: "video",
    name: "Video",
    color: "#4ade80",
    nav: true,
    title: "Short-form video",
    description:
      "How to plan, cut and schedule Shorts, Reels and TikToks, and get a week of posts out of every long video you record.",
  },
  {
    slug: "analytics",
    name: "Analytics",
    color: "#fbbf24",
    nav: true,
    title: "Social media analytics",
    description:
      "Which social media numbers to read, how to compare posts fairly and when to change what you post.",
  },
  {
    slug: "developers",
    name: "Developers",
    color: "#22d3ee",
    nav: true,
    title: "Social media for developers",
    description:
      "Post from the terminal, a script or your own app with the PostMovo MCP server, CLI and REST API.",
  },
  {
    slug: "youtube",
    name: "YouTube",
    color: "#f87171",
    title: "YouTube scheduling and growth",
    description:
      "Guides to scheduling YouTube videos and Shorts, writing titles and descriptions, and posting on a steady rhythm.",
  },
  {
    slug: "tiktok",
    name: "TikTok",
    color: "#f472b6",
    title: "TikTok scheduling and growth",
    description:
      "Guides to scheduling TikTok videos, writing captions that add to the clip, and adapting clips you already posted elsewhere.",
  },
  {
    slug: "instagram",
    name: "Instagram",
    color: "#e879f9",
    title: "Instagram scheduling and growth",
    description:
      "Guides to scheduling Instagram posts, Reels and Stories, and to writing first lines and captions that fit the network.",
  },
  {
    slug: "linkedin",
    name: "LinkedIn",
    color: "#38bdf8",
    title: "LinkedIn scheduling and growth",
    description: "Guides to writing and scheduling LinkedIn posts for a person or a company page.",
  },
  {
    slug: "x",
    name: "X (Twitter)",
    color: "#d4d4d8",
    title: "X (Twitter) scheduling and growth",
    description:
      "Guides to scheduling posts and threads on X and keeping them short enough to read.",
  },
  {
    slug: "claude",
    name: "Claude",
    color: "#fb923c",
    title: "Claude for social media",
    description:
      "Prompts and setups for drafting, scheduling and reviewing your social media posts from Claude, Claude Desktop and Claude Code.",
  },
  {
    slug: "mcp",
    name: "MCP",
    color: "#a78bfa",
    title: "MCP for social media",
    description:
      "How the Model Context Protocol connects AI assistants to your social media schedule, and what to ask once it does.",
  },
];

/** Blog posts, newest first. Each body is `apps/marketing/src/routes/_postmovo/content/blog/<slug>.md`. */
export const postmovoPosts = [
  {
    slug: "schedule-youtube-shorts-with-claude",
    title: "How to schedule YouTube Shorts with Claude",
    date: "2026-12-20",
    updated: "2026-12-21",
    cover: "blog-1",
    topics: ["ai-agents", "youtube", "video", "claude"],
    summary:
      "Connect Claude to PostMovo once, then ask it to title, describe and schedule a week of Shorts. The prompts and the review step that keep you in control.",
  },
  {
    slug: "ai-social-media-manager-for-a-solo-founder",
    title: "An AI social media manager for a one-person company",
    date: "2026-12-18",
    updated: "2026-12-21",
    cover: "blog-2",
    topics: ["ai-agents", "social-media-marketing"],
    summary:
      "What to hand to an AI agent, what to keep for yourself, how to make mistakes cheap, and a weekly routine that takes twenty minutes.",
  },
  {
    slug: "post-from-the-terminal-with-claude-code",
    title: "Post from the terminal with Claude Code",
    date: "2026-12-16",
    updated: "2026-12-21",
    cover: "blog-3",
    topics: ["developers", "ai-agents", "claude", "mcp"],
    summary:
      "Connect Claude Code to PostMovo with one command, then turn a changelog or a merged pull request into drafts and scheduled posts without opening a browser.",
  },
  {
    slug: "cross-post-without-sounding-like-a-robot",
    title: "Cross-post to every network without sounding like a robot",
    date: "2026-12-14",
    updated: "2026-12-21",
    cover: "blog-4",
    topics: ["social-media-marketing", "youtube", "tiktok", "instagram", "linkedin", "x"],
    summary:
      "One idea, a version per network: what to change for YouTube, TikTok, Instagram, LinkedIn and X, and what to leave alone.",
  },
  {
    slug: "read-your-numbers-in-ten-minutes",
    title: "Read your social numbers in ten minutes a week",
    date: "2026-12-12",
    updated: "2026-12-21",
    cover: "blog-5",
    topics: ["analytics", "social-media-marketing"],
    summary:
      "The three numbers worth checking every week, how to compare posts fairly, a ten-minute routine, and when to change your schedule.",
  },
  {
    slug: "one-long-video-many-short-ones",
    title: "Turn one long video into a week of Shorts, Reels and TikToks",
    date: "2026-12-10",
    updated: "2026-12-21",
    cover: "blog-6",
    topics: ["video", "youtube", "tiktok", "instagram"],
    summary:
      "Find the moments worth cutting, export them once, give each network the version it wants, and spread the clips across a week of posts.",
  },
];
