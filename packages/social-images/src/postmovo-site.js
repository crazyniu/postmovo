// PostMovo public site catalogue: the AI agents, channels, news and blog posts its pages list.
// Marketing pages render from it and the route manifest builds their titles and sitemap entries
// from it, so a page and its metadata cannot drift apart.

export const postmovoMcpUrl = "https://app.postmovo.com/mcp";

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
    // The web, desktop and phone apps share one account and connector, so they are one entry.
    slug: "claude",
    name: "Claude",
    icon: "claude",
    accent: "#D97757",
    kind: "Chat assistant",
    surface: "Custom connector for web, desktop and phone",
    docs: "claude",
    tagline: "Plan and schedule posts by asking Claude on the web, desktop or phone.",
    snippet: { label: "Custom connector URL", lang: "text", code: postmovoMcpUrl },
    moreDocs: [{ name: "Claude Desktop", docs: "claude-desktop" }],
    steps: [
      "Open Customize › Connectors in Claude and choose Add custom connector.",
      "Name it PostMovo and paste the MCP URL. Leave the client ID and secret empty.",
      "Sign in to PostMovo and choose read-only or full access. The connector then works in the desktop and phone apps too.",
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
      "command": "postmovo-mcp",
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
 * today; the others open as each network approves our app. `community` and `insights` say whether
 * PostMovo reads the network's comments and its views or followers.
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
    live: true,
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
    live: true,
    draft: true,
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
    live: true,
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
  {
    slug: "tumblr",
    name: "Tumblr",
    color: "#36465D",
    formats: "Text, Photo & Video Posts",
    community: false,
    insights: false,
    live: true,
  },
  {
    slug: "wordpress",
    name: "WordPress",
    color: "#21759B",
    formats: "Blog Posts",
    community: false,
    insights: false,
    live: true,
  },
  {
    slug: "devto",
    name: "DEV Community",
    short: "DEV",
    color: "#0A0A0A",
    formats: "Articles",
    community: false,
    insights: false,
    live: true,
  },
  {
    slug: "hashnode",
    name: "Hashnode",
    color: "#2962FF",
    formats: "Articles",
    community: false,
    insights: false,
    live: true,
  },
  {
    slug: "nostr",
    name: "Nostr",
    color: "#8E30EB",
    formats: "Notes & Photos",
    community: false,
    insights: false,
    live: true,
  },
  {
    slug: "twitch",
    name: "Twitch",
    color: "#9146FF",
    formats: "Chat Messages",
    community: false,
    insights: false,
    live: true,
  },
  {
    slug: "kick",
    name: "Kick",
    color: "#1F9E0A",
    formats: "Chat Messages",
    community: false,
    insights: false,
    live: true,
  },
  {
    slug: "dribbble",
    name: "Dribbble",
    color: "#EA4C89",
    formats: "Shots",
    community: false,
    insights: false,
    live: true,
  },
  {
    slug: "whop",
    name: "Whop",
    color: "#FA4616",
    formats: "Forum Posts",
    community: false,
    insights: false,
    live: true,
  },
  {
    slug: "listmonk",
    name: "listmonk",
    color: "#0055D4",
    formats: "Email Newsletters",
    community: false,
    insights: false,
    live: true,
  },
  {
    slug: "pixelfed",
    name: "Pixelfed",
    color: "#5B3FD6",
    formats: "Photos & Albums",
    community: true,
    insights: true,
    live: true,
  },
  {
    slug: "peertube",
    name: "PeerTube",
    color: "#F1680D",
    formats: "Videos",
    community: true,
    insights: true,
    live: true,
  },
  {
    slug: "lemmy",
    name: "Lemmy",
    color: "#00A846",
    formats: "Discussions, Links & Images",
    community: true,
    insights: false,
    live: true,
  },
  {
    slug: "piefed",
    name: "PieFed",
    color: "#2E7D6B",
    formats: "Discussions, Links & Images",
    community: true,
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
    title: "Unified social media inbox for comments",
    description:
      "Read and answer comments from your channels in one inbox, with saved replies for the questions you get every week, so no question waits for days.",
  },
  {
    slug: "insights",
    name: "Insights",
    menu: "See which posts and channels work best",
    title: "Social media analytics tool and reports",
    description:
      "See views, engagement, followers and watch time for your channels, sort posts to find what worked, and export a PDF or Markdown report.",
  },
  {
    slug: "collaborate",
    name: "Collaborate",
    menu: "Invite your team and approve posts before they go out",
    title: "Social media approval tool for teams",
    description:
      "Set up an approval workflow for social media posts: invite your team, choose who writes and who approves, and review every post before it goes out.",
  },
];

/** Product updates, newest first. Each body is `apps/marketing/src/routes/_postmovo/content/news/<slug>.md`. */
export const postmovoNews = [
  {
    slug: "thirteen-more-networks",
    cover: "news-6",
    title: "14 more networks: Tumblr, WordPress, Twitch and others",
    date: "2026-12-23",
    summary:
      "Connect Tumblr, WordPress, DEV, Hashnode, Nostr, Twitch, Kick, Dribbble, Whop, listmonk, Pixelfed, PeerTube, Lemmy and PieFed, and plan them on one calendar.",
  },
  {
    slug: "discord-telegram-and-media-library",
    cover: "news-1",
    title: "Discord and a shared media library",
    date: "2026-12-20",
    updated: "2026-12-23",
    summary:
      "Post announcements to Discord channels, keep every image and video in one library, and shorten links before you post them.",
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
    slug: "scheduling",
    name: "Scheduling",
    color: "#a3e635",
    nav: true,
    title: "How to schedule social media posts",
    description:
      "Step-by-step guides to scheduling posts and videos on each network, with the limits to know and the mistakes to avoid.",
  },
  {
    slug: "tools",
    name: "Tools",
    color: "#fda4af",
    nav: true,
    title: "Social media tools compared",
    description:
      "Social media schedulers compared on price, networks and limits, with every price checked on the maker's own page and the weak points named.",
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
      "Which social media numbers to read each week, how to compare posts fairly, how to find your best time to post and when to change your plan.",
  },
  {
    slug: "developers",
    name: "Developers",
    color: "#22d3ee",
    nav: true,
    title: "Social media for developers",
    description:
      "Post from the terminal, a script or your own app: guides to the PostMovo MCP server, the CLI, the REST API and the n8n node.",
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
    description:
      "Guides to writing and scheduling LinkedIn posts for a personal profile or a company page, and to adapting posts from other networks.",
  },
  {
    slug: "x",
    name: "X (Twitter)",
    color: "#d4d4d8",
    title: "X (Twitter) scheduling and growth",
    description:
      "Guides to scheduling posts and threads on X, splitting a long idea into parts and keeping every post short enough to read.",
  },
  {
    slug: "community-channels",
    name: "Discord & Telegram",
    color: "#818cf8",
    title: "Scheduling for Discord and Telegram",
    description:
      "Guides to scheduling announcements in Discord servers and posts in Telegram channels and groups, and to writing ones people read.",
  },
  {
    slug: "open-networks",
    name: "Bluesky & fediverse",
    color: "#7dd3fc",
    title: "Bluesky, Mastodon and the fediverse",
    description:
      "Guides to posting and growing on Bluesky, Mastodon and the other open networks: scheduling, feeds, handles and what a small business can expect.",
  },
  {
    slug: "twitch",
    name: "Twitch & Kick",
    color: "#c4b5fd",
    title: "Twitch and Kick for streamers",
    description:
      "Guides for streamers on Twitch and Kick: announcing a stream, being found outside the directory, and how the two platforms pay and what they ask.",
  },
  {
    slug: "automation",
    name: "Automation",
    color: "#2dd4bf",
    title: "Social media automation",
    description:
      "How to draft and schedule social media posts from n8n, a script or your own app with the PostMovo API, and keep every run safe to repeat.",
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
    slug: "social-media-content-ideas",
    title: "50 social media content ideas, and how to never run out",
    date: "2026-12-23",
    cover: "blog-73",
    topics: ["social-media-marketing", "scheduling"],
    summary:
      "50 social media content ideas in eight groups, one line each, three of them written out as posts, and a simple method that keeps your idea list full.",
  },
  {
    slug: "buffer-vs-hootsuite",
    title: "Buffer vs Hootsuite: prices and features compared",
    date: "2026-12-23",
    cover: "blog-83",
    topics: ["tools", "scheduling", "social-media-marketing"],
    summary:
      "Buffer or Hootsuite? Prices for 1, 5, 10 and 25 accounts, users, approvals, statistics, inbox, listening and trials, and who should take which.",
  },
  {
    slug: "youtube-algorithm",
    title: "YouTube algorithm: how it works and what you can change",
    date: "2026-12-23",
    cover: "blog-53",
    topics: ["youtube", "video", "analytics"],
    summary:
      "How YouTube picks videos for home, suggested, search and Shorts, in YouTube's own words, plus the myths it has answered and an eight-week routine.",
  },
  {
    slug: "how-to-schedule-instagram-stories",
    title: "How to schedule Instagram Stories for free",
    date: "2026-12-23",
    cover: "blog-63",
    topics: ["scheduling", "instagram"],
    summary:
      "Schedule Instagram Stories in Meta Business Suite, step by step: links and stickers, the limits, how far ahead, and why the option is missing.",
  },
  {
    slug: "how-to-schedule-mastodon-posts",
    title: "How to schedule Mastodon posts: apps, steps, limits",
    date: "2026-12-23",
    cover: "blog-43",
    topics: ["open-networks", "scheduling"],
    summary:
      "Mastodon has no schedule button, but its servers can do it. See which web and phone apps show it, the exact steps, and all limits.",
  },
  {
    slug: "social-media-plan-for-small-business",
    title: "A one-page social media plan for small business",
    date: "2026-12-23",
    cover: "blog-74",
    topics: ["social-media-marketing", "scheduling"],
    summary:
      "A social media plan for a small business that fits on one page and takes two hours a week, with a filled-in example, an empty template and a 90-day review.",
  },
  {
    slug: "buffer-vs-later",
    title: "Buffer vs Later: which one fits you?",
    date: "2026-12-23",
    cover: "blog-84",
    topics: ["tools", "scheduling", "instagram"],
    summary:
      "Buffer vs Later in plain numbers: channels against social sets, real prices for six cases, networks, visual planning and what happens to link in bio.",
  },
  {
    slug: "how-to-get-more-views-on-youtube-shorts",
    title: "How to get more views on YouTube Shorts",
    date: "2026-12-23",
    cover: "blog-54",
    topics: ["youtube", "video", "analytics"],
    summary:
      "How Shorts views are counted, how to read stayed to watch, what to do in the first second, and a four-week test plan you can copy.",
  },
  {
    slug: "how-to-schedule-threads-posts",
    title: "How to schedule Threads posts in the app and on the web",
    date: "2026-12-23",
    cover: "blog-64",
    topics: ["scheduling", "social-media-marketing"],
    summary:
      "How to schedule Threads posts step by step, where scheduled posts hide, how to change them, the limits, and what to do with a thread of several parts.",
  },
  {
    slug: "how-to-schedule-tumblr-posts",
    title: "How to schedule Tumblr posts and use the queue",
    date: "2026-12-23",
    cover: "blog-44",
    topics: ["scheduling", "social-media-marketing"],
    summary:
      "Schedule or queue? Learn the difference on Tumblr, the steps on web and app, where your waiting posts are, and the daily limits.",
  },
  {
    slug: "social-media-kpis",
    title: "Social media KPIs: which numbers fit your goal",
    date: "2026-12-23",
    cover: "blog-75",
    topics: ["analytics", "social-media-marketing"],
    summary:
      "Social media KPIs by goal with their formulas, the vanity numbers to skip, a way to set targets from your own last 12 weeks, and one full example.",
  },
  {
    slug: "metricool-alternatives",
    title: "7 Metricool alternatives, sorted by reason to leave",
    date: "2026-12-23",
    cover: "blog-85",
    topics: ["tools", "analytics", "scheduling"],
    summary:
      "Metricool alternatives with free plans and prices: what to take if you need LinkedIn or X for free, cheaper approvals or a better inbox, and when to stay.",
  },
  {
    slug: "monetize-youtube-shorts",
    title: "How to monetize YouTube Shorts: rules for 2026 and 2027",
    date: "2026-12-23",
    cover: "blog-55",
    topics: ["youtube", "video"],
    summary:
      "The subscriber and view thresholds today and from February 2027, how Shorts ad money is shared, a worked example, and other ways to earn.",
  },
  {
    slug: "instagram-algorithm",
    title: "How the Instagram algorithm works, according to Instagram",
    date: "2026-12-23",
    cover: "blog-65",
    topics: ["instagram", "analytics", "social-media-marketing"],
    summary:
      "What Instagram itself says about ranking in Feed, Reels, Stories, Explore and Search, what that means for a small account, and how to check your status.",
  },
  {
    slug: "how-to-grow-on-bluesky",
    title: "How to grow on Bluesky: what works, with sources",
    date: "2026-12-23",
    cover: "blog-45",
    topics: ["open-networks", "social-media-marketing"],
    summary:
      "Grow on Bluesky with topic feeds, starter packs, good replies and your own domain. Every tip has a source, plus a 30-day plan.",
  },
  {
    slug: "social-media-report-template",
    title: "Social media report template: one page a month",
    date: "2026-12-23",
    cover: "blog-76",
    topics: ["analytics", "social-media-marketing"],
    summary:
      "A one-page social media report template to copy, a filled-in example, help with the “what we learned” part, and what changes for a boss or a client.",
  },
  {
    slug: "sprout-social-alternatives",
    title: "7 Sprout Social alternatives for smaller budgets",
    date: "2026-12-23",
    cover: "blog-86",
    topics: ["tools", "social-media-marketing", "analytics"],
    summary:
      "What Sprout Social costs per seat today, seven cheaper tools with prices for a team of three and ten accounts, and an honest list of what you give up.",
  },
  {
    slug: "youtube-shorts-ideas",
    title: "32 YouTube Shorts ideas and how to film each one",
    date: "2026-12-23",
    cover: "blog-56",
    topics: ["youtube", "video", "social-media-marketing"],
    summary:
      "32 concrete Shorts ideas for faceless channels, small businesses, beginners and long videos, each with one line on how to film it with a phone.",
  },
  {
    slug: "instagram-reels-ideas-for-business",
    title: "30 Instagram Reels ideas for business, with a shot list",
    date: "2026-12-23",
    cover: "blog-66",
    topics: ["instagram", "video", "social-media-marketing"],
    summary:
      "30 Instagram Reels ideas for a small business, sorted by goal, each with one line on how to film it, plus a four-shot recipe and an example to copy.",
  },
  {
    slug: "what-is-the-fediverse",
    title: "What is the fediverse? A plain guide with an app list",
    date: "2026-12-23",
    cover: "blog-46",
    topics: ["open-networks", "social-media-marketing"],
    summary:
      "The fediverse in plain words: how it works, the main apps, what Threads and Bluesky have to do with it, and how to start.",
  },
  {
    slug: "how-to-write-social-media-captions",
    title: "How to write social media captions: 10 before and after",
    date: "2026-12-23",
    cover: "blog-77",
    topics: ["social-media-marketing", "instagram", "linkedin"],
    summary:
      "How to write social media captions people read: a four-part structure, the right length per network, 10 before and after examples and a checklist.",
  },
  {
    slug: "postiz-alternatives",
    title: "Postiz alternatives: open source, hosted and free",
    date: "2026-12-23",
    cover: "blog-87",
    topics: ["tools", "developers", "scheduling"],
    summary:
      "Postiz alternatives compared fairly: Mixpost, TryPost and two more for your own server, hosted tools with a free plan, and costs by channel.",
  },
  {
    slug: "youtube-titles-and-descriptions",
    title: "YouTube titles and descriptions: limits and a template",
    date: "2026-12-23",
    cover: "blog-57",
    topics: ["youtube", "video"],
    summary:
      "Title and description limits, what shows before the cut, nine title patterns with examples, chapter rules and a description template to copy.",
  },
  {
    slug: "instagram-bio-ideas-for-business",
    title: "Instagram bio ideas for business: 24 examples by trade",
    date: "2026-12-23",
    cover: "blog-67",
    topics: ["instagram", "social-media-marketing"],
    summary:
      "A simple formula for an Instagram business bio in 150 characters, 24 examples by trade, and how to use the name field, links and buttons around it.",
  },
  {
    slug: "wordpress-auto-post-to-social-media",
    title: "WordPress auto post to social media: 4 ways and costs",
    date: "2026-12-23",
    cover: "blog-47",
    topics: ["automation", "tools", "scheduling"],
    summary:
      "Share new WordPress posts to social media automatically: Jetpack Social, plugins, RSS and schedulers, with prices and better texts.",
  },
  {
    slug: "utm-links-for-social-media",
    title: "UTM links for social media: a simple guide",
    date: "2026-12-23",
    cover: "blog-78",
    topics: ["analytics", "social-media-marketing"],
    summary:
      "What UTM parameters mean, a naming scheme to copy, how to build the links, where to read them in Google Analytics 4, and the mistakes that ruin the data.",
  },
  {
    slug: "publer-alternatives",
    title: "7 Publer alternatives with prices for real setups",
    date: "2026-12-23",
    cover: "blog-88",
    topics: ["tools", "scheduling", "social-media-marketing"],
    summary:
      "Seven Publer alternatives by reason: statistics without a second plan, X for free, client approvals or several brands, with prices for ten accounts.",
  },
  {
    slug: "tiktok-algorithm",
    title: "TikTok algorithm: how the For You feed works",
    date: "2026-12-23",
    cover: "blog-58",
    topics: ["tiktok", "video", "analytics"],
    summary:
      "How TikTok's For You feed picks videos according to TikTok itself, which signals count, what keeps a video out, and how to reset your feed.",
  },
  {
    slug: "instagram-collab-posts",
    title: "Instagram collab posts: how to invite, accept and fix them",
    date: "2026-12-23",
    cover: "blog-68",
    topics: ["instagram", "social-media-marketing"],
    summary:
      "How Instagram collab posts work: up to five collaborators, how to invite, accept and remove, private accounts, statistics, and why an invite fails.",
  },
  {
    slug: "telegram-channel-for-business",
    title: "Telegram channel for business: setup, posts and growth",
    date: "2026-12-23",
    cover: "blog-48",
    topics: ["community-channels", "social-media-marketing"],
    summary:
      "Set up a Telegram channel for your business step by step. Channel, group or business account, what to post, and first subscribers.",
  },
  {
    slug: "social-media-holidays-2027",
    title: "Social media holidays 2027: the calendar by month",
    date: "2026-12-23",
    cover: "blog-79",
    topics: ["social-media-marketing", "scheduling"],
    summary:
      "A social media holiday calendar for 2027 with checked dates and weekdays: public holidays, Easter, Ramadan, Diwali, Black Friday and awareness days.",
  },
  {
    slug: "mcp-servers-for-marketing",
    title: "Official MCP servers for marketing: the 2027 list",
    date: "2026-12-23",
    cover: "blog-89",
    topics: ["mcp", "ai-agents", "tools", "analytics"],
    summary:
      "Official MCP servers for marketing: analytics, ads, search data, CRM, design and social media. What each may do, how it signs in and how to stay safe.",
  },
  {
    slug: "tiktok-zero-views",
    title: "0 views on TikTok: why it happens and how to fix it",
    date: "2026-12-23",
    cover: "blog-59",
    topics: ["tiktok", "video"],
    summary:
      "Why a TikTok video has 0 views: a table of causes, the five checks to make in the app, what to do for each, and what is only a rumor.",
  },
  {
    slug: "linkedin-algorithm",
    title: "The LinkedIn algorithm: what is known and what is guessed",
    date: "2026-12-23",
    cover: "blog-69",
    topics: ["linkedin", "analytics", "social-media-marketing"],
    summary:
      "What LinkedIn itself says about ranking in the feed, what changed in 2026, what studies show about links, hashtags and dwell time, and what to do.",
  },
  {
    slug: "discord-marketing",
    title: "Discord marketing for small brands: a simple guide",
    date: "2026-12-23",
    cover: "blog-49",
    topics: ["community-channels", "social-media-marketing"],
    summary:
      "What a Discord server is good for, a structure with five channels, roles, events, what to avoid, and how to measure a small server.",
  },
  {
    slug: "product-launch-on-social-media",
    title: "Product launch on social media: a 6-week plan",
    date: "2026-12-23",
    cover: "blog-80",
    topics: ["social-media-marketing", "scheduling"],
    summary:
      "A product launch plan for social media on a small budget: a six-week timeline, example posts for each phase, a launch-day checklist and a plan B.",
  },
  {
    slug: "chatgpt-prompts-for-social-media",
    title: "20 ChatGPT prompts for social media you can copy",
    date: "2026-12-23",
    cover: "blog-90",
    topics: ["ai-agents", "social-media-marketing"],
    summary:
      "20 finished ChatGPT prompts for ideas, hooks, adapting, replies, planning and analysis, each with the reason it works and what to check in the answer.",
  },
  {
    slug: "tiktok-for-small-business",
    title: "TikTok for small business: a 30-day plan",
    date: "2026-12-23",
    cover: "blog-60",
    topics: ["tiktok", "social-media-marketing", "video"],
    summary:
      "Personal or business account, which music you may use, what to film, a plan for the first 30 days, and an honest look at TikTok Shop and ads.",
  },
  {
    slug: "what-to-post-on-linkedin",
    title: "What to post on LinkedIn: 27 ideas and 3 finished posts",
    date: "2026-12-23",
    cover: "blog-70",
    topics: ["linkedin", "social-media-marketing"],
    summary:
      "What to post on LinkedIn when you have no idea: 15 ideas for your profile, 12 for a company page, a weekly rhythm of one hour and three finished posts.",
  },
  {
    slug: "announce-twitch-stream-on-discord",
    title: "How to announce your Twitch stream on Discord",
    date: "2026-12-23",
    cover: "blog-50",
    topics: ["twitch", "community-channels", "automation"],
    summary:
      "Announce your Twitch stream on Discord with a free bot or by hand. Includes message templates, a stream day timetable and Bluesky.",
  },
  {
    slug: "social-media-competitor-analysis",
    title: "Social media competitor analysis in one hour",
    date: "2026-12-23",
    cover: "blog-81",
    topics: ["analytics", "social-media-marketing"],
    summary:
      "How to do a social media competitor analysis in one hour with free means: a table to copy, public ad libraries, what to note and what not to copy.",
  },
  {
    slug: "write-social-media-posts-with-ai",
    title: "How to write social media posts with AI in your voice",
    date: "2026-12-23",
    cover: "blog-91",
    topics: ["ai-agents", "social-media-marketing"],
    summary:
      "Write social media posts with AI that sound like you: voice sample, facts first, an editing pass, a before and after, and when you must label AI content.",
  },
  {
    slug: "link-in-tiktok-bio",
    title: "Link in TikTok bio: who gets it and how to add it",
    date: "2026-12-23",
    cover: "blog-61",
    topics: ["tiktok", "social-media-marketing"],
    summary:
      "Who gets a clickable link in the TikTok bio, how to add it, why it does not work, and what to do when you have fewer than 1,000 followers.",
  },
  {
    slug: "linkedin-carousel-posts",
    title: "LinkedIn carousel posts: size, steps and an outline",
    date: "2026-12-23",
    cover: "blog-71",
    topics: ["linkedin", "social-media-marketing", "scheduling"],
    summary:
      "How to make a LinkedIn carousel from a PDF: sizes and page limits, the steps, design rules, a nine-page outline with text, and the end of the old format.",
  },
  {
    slug: "twitch-vs-kick",
    title: "Twitch vs Kick: money, rules and audience compared",
    date: "2026-12-23",
    cover: "blog-51",
    topics: ["twitch", "video"],
    summary:
      "Twitch or Kick? Compare the revenue split, partner requirements, streaming on both, audience and rules, with official terms.",
  },
  {
    slug: "user-generated-content",
    title: "User-generated content: how to ask, credit and label",
    date: "2026-12-23",
    cover: "blog-82",
    topics: ["social-media-marketing", "instagram", "tiktok"],
    summary:
      "User-generated content for small brands: how to get customers to post, a permission message to copy, how to give credit, and the FTC rules in plain words.",
  },
  {
    slug: "rss-to-social-media",
    title: "RSS to social media: auto-post without doubles",
    date: "2026-12-23",
    cover: "blog-92",
    topics: ["automation", "developers", "tools"],
    summary:
      "Post new RSS items to social media automatically: plugins, IFTTT, Zapier and schedulers compared, plus an n8n workflow that never posts an item twice.",
  },
  {
    slug: "youtube-shorts-vs-tiktok-vs-reels",
    title: "YouTube Shorts vs TikTok vs Reels: which one first?",
    date: "2026-12-23",
    cover: "blog-62",
    topics: ["video", "youtube", "tiktok", "instagram"],
    summary:
      "Shorts, TikTok and Reels compared by length, reach, links, money, music and search, which one to start with, and how to use one clip on all three.",
  },
  {
    slug: "pinterest-marketing",
    title: "Pinterest marketing for small business: a simple plan",
    date: "2026-12-23",
    cover: "blog-72",
    topics: ["social-media-marketing", "scheduling", "analytics"],
    summary:
      "How Pinterest works as a search engine, how to set up boards, Pins and keywords, how early to plan for seasons, a one-month plan and what to measure.",
  },
  {
    slug: "how-to-grow-on-twitch",
    title: "How to grow on Twitch: a weekly plan for small channels",
    date: "2026-12-23",
    cover: "blog-52",
    topics: ["twitch", "video"],
    summary:
      "Small Twitch channels are hard to find. Learn what helps: a fixed schedule, the right category, clips, raids and a weekly plan.",
  },
  {
    slug: "social-media-image-sizes",
    title: "Social media image sizes for 2027: a cheat sheet",
    date: "2026-12-23",
    cover: "blog-23",
    topics: ["social-media-marketing", "instagram", "youtube", "linkedin", "x"],
    summary:
      "Post, profile and cover sizes for 13 networks in one table, the three sizes that cover almost everything, and how to stop a picture from being cropped.",
  },
  {
    slug: "buffer-alternatives",
    title: "8 Buffer alternatives compared, with prices",
    date: "2026-12-23",
    cover: "blog-28",
    topics: ["tools", "social-media-marketing"],
    summary:
      "What Buffer does well, when it makes sense to leave, and eight alternatives with prices checked in December 2026, including where each one is weaker.",
  },
  {
    slug: "social-media-character-limits",
    title: "Social media character limits for 2027",
    date: "2026-12-23",
    cover: "blog-24",
    topics: ["social-media-marketing", "scheduling", "x", "linkedin"],
    summary:
      "Character limits for posts, captions, titles and bios on 20 networks, how each one counts links and emoji, and how much text shows before the cut.",
  },
  {
    slug: "how-often-to-post-on-social-media",
    title: "How often to post on social media in 2027",
    date: "2026-12-23",
    cover: "blog-36",
    topics: ["social-media-marketing", "analytics"],
    summary:
      "How often to post on each network: a starting point per platform, what the data does and does not show, and how to find a rhythm you can keep up.",
  },
  {
    slug: "hootsuite-alternatives",
    title: "7 Hootsuite alternatives for small teams",
    date: "2026-12-23",
    cover: "blog-29",
    topics: ["tools", "social-media-marketing"],
    summary:
      "Hootsuite is built and priced for larger teams. Seven alternatives with prices checked in December 2026, who each one suits, and how to switch safely.",
  },
  {
    slug: "social-media-video-length-limits",
    title: "Video length limits: Reels, TikTok, Shorts and more",
    date: "2026-12-23",
    cover: "blog-25",
    topics: ["video", "youtube", "tiktok", "instagram"],
    summary:
      "How long a video can be on each network, the file size and shape it wants, and why the longest allowed length is rarely the one you should use.",
  },
  {
    slug: "free-social-media-schedulers",
    title: "The best free social media schedulers in 2027",
    date: "2026-12-23",
    cover: "blog-30",
    topics: ["tools", "scheduling"],
    summary:
      "What the free plans of popular social media schedulers really include, which networks they leave out, and when the networks' own schedulers are enough.",
  },
  {
    slug: "how-to-schedule-posts-on-x",
    title: "How to schedule posts on X (Twitter)",
    date: "2026-12-23",
    cover: "blog-31",
    topics: ["scheduling", "x"],
    summary:
      "Schedule posts on X from the web or with a tool: the steps, where scheduled posts are kept, what cannot be scheduled and why tools charge for X.",
  },
  {
    slug: "schedule-social-media-posts-with-claude",
    title: "How to schedule social media posts with Claude",
    date: "2026-12-23",
    cover: "blog-35",
    topics: ["ai-agents", "claude", "mcp", "scheduling"],
    summary:
      "Connect Claude to your scheduler once, then have it draft, check and schedule posts. Setup, a first post in two steps and prompts for a whole week.",
  },
  {
    slug: "open-source-social-media-schedulers",
    title: "Open source social media schedulers compared",
    date: "2026-12-23",
    cover: "blog-27",
    topics: ["tools", "developers"],
    summary:
      "Which open source social media schedulers are maintained today, what you need to host one yourself, and the hidden work: a developer app for each network.",
  },
  {
    slug: "how-many-hashtags-to-use",
    title: "How many hashtags to use on each network",
    date: "2026-12-23",
    cover: "blog-26",
    topics: ["social-media-marketing", "instagram", "tiktok", "linkedin"],
    summary:
      "The hashtag limits on Instagram, TikTok, YouTube and nine other networks, how many are worth using, and a five-minute way to choose the right ones.",
  },
  {
    slug: "how-to-schedule-bluesky-posts",
    title: "How to schedule Bluesky posts",
    date: "2026-12-23",
    cover: "blog-32",
    topics: ["scheduling", "open-networks", "social-media-marketing"],
    summary:
      "Bluesky has no built-in scheduler. How to schedule posts, threads, images and video with a tool, connect it safely and stay within the limits.",
  },
  {
    slug: "social-media-hooks",
    title: "Social media hooks: 8 types with examples",
    date: "2026-12-23",
    cover: "blog-38",
    topics: ["social-media-marketing", "video"],
    summary:
      "Eight kinds of hook for posts and videos, with examples you can adapt, a five-minute way to write your own and a fair way to test which ones work.",
  },
  {
    slug: "how-to-schedule-facebook-posts",
    title: "How to schedule Facebook posts, Reels and Stories",
    date: "2026-12-23",
    cover: "blog-33",
    topics: ["scheduling", "social-media-marketing"],
    summary:
      "Schedule Facebook posts for a Page, a group or a profile: the steps in Meta Business Suite, the time limits, and what to do when a post does not go out.",
  },
  {
    slug: "how-to-calculate-engagement-rate",
    title: "How to calculate engagement rate, with examples",
    date: "2026-12-23",
    cover: "blog-39",
    topics: ["analytics", "social-media-marketing"],
    summary:
      "Four engagement rate formulas with worked examples, what each network counts as engagement, and how to tell whether your own rate is any good.",
  },
  {
    slug: "content-pillars-for-social-media",
    title: "Content pillars for social media, with examples",
    date: "2026-12-23",
    cover: "blog-37",
    topics: ["social-media-marketing"],
    summary:
      "How to choose three to five content pillars, examples for six kinds of business, a way to get twenty posts from each one and a template to copy.",
  },
  {
    slug: "how-to-schedule-pinterest-pins",
    title: "How to schedule Pinterest Pins",
    date: "2026-12-23",
    cover: "blog-34",
    topics: ["scheduling", "social-media-marketing"],
    summary:
      "Schedule Pins on Pinterest itself or with a tool: the steps, how far ahead you can plan, the limits on scheduled Pins and a rhythm that suits search.",
  },
  {
    slug: "social-media-automation",
    title: "Social media automation: what to automate, what not",
    date: "2026-12-23",
    cover: "blog-42",
    topics: ["automation", "social-media-marketing", "ai-agents"],
    summary:
      "Which social media tasks to automate, which to leave to a person, three levels from a simple queue to a workflow, and the rules that protect your account.",
  },
  {
    slug: "manage-multiple-social-media-accounts",
    title: "How to manage multiple social media accounts",
    date: "2026-12-23",
    cover: "blog-40",
    topics: ["social-media-marketing", "scheduling"],
    summary:
      "One brand on many networks, several clients or three YouTube channels: how to set up each case, a weekly routine and what to look for in a tool.",
  },
  {
    slug: "social-media-audit",
    title: "How to do a social media audit in two hours",
    date: "2026-12-23",
    cover: "blog-41",
    topics: ["analytics", "social-media-marketing"],
    summary:
      "A social media audit in seven steps: accounts, profiles, access, numbers, content, peers and decisions, with tables and a one-page template to copy.",
  },
  {
    slug: "how-to-schedule-youtube-videos-and-shorts",
    title: "How to schedule YouTube videos and Shorts",
    date: "2026-12-21",
    cover: "blog-7",
    topics: ["video", "youtube", "scheduling"],
    summary:
      "Schedule YouTube videos and Shorts in YouTube Studio or from a scheduler: the steps, the limits that trip people up and a checklist before you set the time.",
  },
  {
    slug: "what-is-mcp-for-social-media",
    title: "What is an MCP server? MCP for social media, explained",
    date: "2026-12-21",
    updated: "2026-12-23",
    cover: "blog-15",
    topics: ["ai-agents", "mcp"],
    summary:
      "What MCP means in plain words, what an MCP server lets ChatGPT or Claude do with your social media schedule, and what to check before you connect one.",
  },
  {
    slug: "social-media-content-calendar",
    title: "How to build a social media content calendar",
    date: "2026-12-21",
    updated: "2026-12-23",
    cover: "blog-14",
    topics: ["social-media-marketing", "scheduling"],
    summary:
      "Build a social media content calendar in seven steps: themes, a rhythm for each channel, a sample week, a spreadsheet layout and a monthly review.",
  },
  {
    slug: "schedule-social-media-posts-with-chatgpt",
    title: "How to schedule social media posts with ChatGPT",
    date: "2026-12-21",
    updated: "2026-12-23",
    cover: "blog-16",
    topics: ["ai-agents", "mcp", "social-media-marketing"],
    summary:
      "Connect ChatGPT to PostMovo once, then ask it to draft and schedule your posts. Setup steps, prompts for a whole week, and the limits to know first.",
  },
  {
    slug: "how-to-schedule-discord-announcements",
    title: "How to schedule Discord messages and announcements",
    date: "2026-12-21",
    cover: "blog-8",
    topics: ["social-media-marketing", "community-channels", "scheduling"],
    summary:
      "Discord has no send-later button. Schedule messages and announcements through a webhook, show times in every member\u2019s time zone and avoid the usual mistakes.",
  },
  {
    slug: "find-your-best-time-to-post",
    title: "How to find your best time to post on social media",
    date: "2026-12-21",
    updated: "2026-12-23",
    cover: "blog-19",
    topics: ["analytics", "social-media-marketing"],
    summary:
      "Published charts describe other people's audiences. A four-week method to find your own best time to post from your own numbers, one network at a time.",
  },
  {
    slug: "how-to-schedule-telegram-channel-posts",
    title: "How to schedule Telegram channel posts",
    date: "2026-12-21",
    updated: "2026-12-23",
    cover: "blog-9",
    topics: ["social-media-marketing", "community-channels", "scheduling"],
    summary:
      "Schedule Telegram channel posts with Telegram\u2019s own scheduler or from one calendar with your other channels. Steps, character limits and a checklist.",
  },
  {
    slug: "social-media-api-schedule-posts-with-one-request",
    title: "Social media API: schedule posts from your own code",
    date: "2026-12-21",
    updated: "2026-12-23",
    cover: "blog-17",
    topics: ["developers", "automation"],
    summary:
      "Create a post for several channels with one request to the PostMovo REST API, then validate it, schedule it and read each channel's result, with curl.",
  },
  {
    slug: "batch-a-month-of-social-media-content",
    title: "How to batch a month of social media content",
    date: "2026-12-21",
    updated: "2026-12-23",
    cover: "blog-21",
    topics: ["social-media-marketing"],
    summary:
      "Content batching step by step: collect ideas, write, make visuals and schedule a month of social media posts in one or two sittings, with a timetable.",
  },
  {
    slug: "how-to-schedule-instagram-posts-and-reels",
    title: "How to schedule Instagram posts and Reels",
    date: "2026-12-21",
    updated: "2026-12-23",
    cover: "blog-11",
    topics: ["social-media-marketing", "instagram", "video", "scheduling"],
    summary:
      "Schedule Instagram posts, carousels and Reels in the app, in Meta Business Suite or from a scheduler. The steps, the limits and the mistakes to avoid.",
  },
  {
    slug: "automate-social-media-with-n8n",
    title: "n8n social media automation: schedule posts from a workflow",
    date: "2026-12-21",
    updated: "2026-12-23",
    cover: "blog-18",
    topics: ["developers", "automation"],
    summary:
      "Install the node, add an API key and build an n8n workflow that drafts, validates and schedules social media posts, and stays safe to run twice.",
  },
  {
    slug: "how-to-schedule-tiktok-videos",
    title: "How to schedule TikTok videos, step by step",
    date: "2026-12-21",
    updated: "2026-12-23",
    cover: "blog-10",
    topics: ["video", "tiktok", "scheduling"],
    summary:
      "How to schedule TikTok videos in TikTok Studio or from a scheduling tool, what scheduling cannot do, the limits to check and a weekly batching routine.",
  },
  {
    slug: "social-media-approval-workflow-for-small-teams",
    title: "A social media approval workflow for small teams",
    date: "2026-12-21",
    updated: "2026-12-23",
    cover: "blog-20",
    topics: ["social-media-marketing"],
    summary:
      "A three-step approval workflow for teams of two to ten: who approves, what they check, the rules that keep review fast, and how to set it up.",
  },
  {
    slug: "how-to-schedule-linkedin-posts",
    title: "How to schedule LinkedIn posts for a profile or a page",
    date: "2026-12-21",
    updated: "2026-12-23",
    cover: "blog-12",
    topics: ["social-media-marketing", "linkedin", "scheduling"],
    summary:
      "Schedule LinkedIn posts for a profile or a company page: LinkedIn\u2019s built-in scheduler, when a tool helps, the limits and a half-hour weekly routine.",
  },
  {
    slug: "reply-to-comments-faster-with-saved-replies",
    title: "How to manage social media comments with saved replies",
    date: "2026-12-21",
    cover: "blog-22",
    topics: ["social-media-marketing"],
    summary:
      "Sort comments into four kinds, write saved replies that still sound like you, and clear your inbox in fifteen minutes a day. Sample replies included.",
  },
  {
    slug: "how-to-schedule-a-thread-on-x-threads-and-bluesky",
    title: "How to schedule a thread on X, Threads and Bluesky",
    date: "2026-12-21",
    updated: "2026-12-23",
    cover: "blog-13",
    topics: ["social-media-marketing", "x", "scheduling"],
    summary:
      "Write a thread once and schedule it on X, Threads and Bluesky: each network\u2019s limits, an outline that holds together and how to adapt one idea for three.",
  },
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
    updated: "2026-12-23",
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
    updated: "2026-12-23",
    cover: "blog-6",
    topics: ["video", "youtube", "tiktok", "instagram"],
    summary:
      "Find the moments worth cutting, export them once, give each network the version it wants, and spread the clips across a week of posts.",
  },
];
