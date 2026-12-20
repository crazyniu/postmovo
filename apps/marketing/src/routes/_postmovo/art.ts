// Every image the PostMovo site ships. Paths are written out in full because the asset
// manifest check (scripts/asset-surfaces.mjs) finds assets by their literal references.
export const art = {
	videoBanner: '/assets/marketing/postmovo/video-banner.webp'
} as const;

// One mascot per AI agent guide, each in its own material, drawn on a transparent background.
const agentMascots = {
	chatgpt: '/assets/marketing/postmovo/agents/chatgpt.webp',
	claude: '/assets/marketing/postmovo/agents/claude.webp',
	'claude-desktop': '/assets/marketing/postmovo/agents/claude-desktop.webp',
	'claude-code': '/assets/marketing/postmovo/agents/claude-code.webp',
	codex: '/assets/marketing/postmovo/agents/codex.webp',
	cursor: '/assets/marketing/postmovo/agents/cursor.webp',
	'gemini-cli': '/assets/marketing/postmovo/agents/gemini-cli.webp',
	'github-copilot': '/assets/marketing/postmovo/agents/github-copilot.webp',
	'vs-code': '/assets/marketing/postmovo/agents/vs-code.webp',
	grok: '/assets/marketing/postmovo/agents/grok.webp',
	'grok-bot': '/assets/marketing/postmovo/agents/grok-bot.webp',
	openclaw: '/assets/marketing/postmovo/agents/openclaw.webp',
	hermes: '/assets/marketing/postmovo/agents/hermes.webp',
	opencode: '/assets/marketing/postmovo/agents/opencode.webp',
	perplexity: '/assets/marketing/postmovo/agents/perplexity.webp',
	devin: '/assets/marketing/postmovo/agents/devin.webp',
	antigravity: '/assets/marketing/postmovo/agents/antigravity.webp'
} as const;
export const agentArt = (slug: string): string =>
	Object.entries(agentMascots).find(([key]) => key === slug)?.[1] ?? agentMascots.claude;

// Sample people and media for product illustrations. They are not customers.
export const avatars = [
	'/assets/marketing/postmovo/avatar-1.webp',
	'/assets/marketing/postmovo/avatar-2.webp',
	'/assets/marketing/postmovo/avatar-3.webp',
	'/assets/marketing/postmovo/avatar-4.webp',
	'/assets/marketing/postmovo/avatar-5.webp',
	'/assets/marketing/postmovo/avatar-6.webp'
] as const;

export const media = [
	'/assets/marketing/postmovo/media-1.webp',
	'/assets/marketing/postmovo/media-2.webp',
	'/assets/marketing/postmovo/media-3.webp',
	'/assets/marketing/postmovo/media-4.webp'
] as const;

const covers = {
	'blog-1': '/assets/marketing/postmovo/blog-1.webp',
	'blog-2': '/assets/marketing/postmovo/blog-2.webp',
	'blog-3': '/assets/marketing/postmovo/blog-3.webp',
	'blog-4': '/assets/marketing/postmovo/blog-4.webp',
	'blog-5': '/assets/marketing/postmovo/blog-5.webp',
	'blog-6': '/assets/marketing/postmovo/blog-6.webp',
	'news-1': '/assets/marketing/postmovo/news-1.webp',
	'news-2': '/assets/marketing/postmovo/news-2.webp',
	'news-3': '/assets/marketing/postmovo/news-3.webp',
	'news-4': '/assets/marketing/postmovo/news-4.webp',
	'news-5': '/assets/marketing/postmovo/news-5.webp'
} as const;
export const coverSrc = (cover: string): string =>
	Object.entries(covers).find(([key]) => key === cover)?.[1] ?? covers['blog-1'];

const clients = {
	antigravity: '/assets/marketing/postmovo/clients/antigravity.svg',
	chatgpt: '/assets/marketing/postmovo/clients/chatgpt.svg',
	claude: '/assets/marketing/postmovo/clients/claude.svg',
	codex: '/assets/marketing/postmovo/clients/codex.svg',
	cursor: '/assets/marketing/postmovo/clients/cursor.svg',
	devin: '/assets/marketing/postmovo/clients/devin.svg',
	gemini: '/assets/marketing/postmovo/clients/gemini.svg',
	'github-copilot': '/assets/marketing/postmovo/clients/github-copilot.svg',
	grok: '/assets/marketing/postmovo/clients/grok.svg',
	hermes: '/assets/marketing/postmovo/clients/hermes.png',
	openclaw: '/assets/marketing/postmovo/clients/openclaw.svg',
	opencode: '/assets/marketing/postmovo/clients/opencode.svg',
	perplexity: '/assets/marketing/postmovo/clients/perplexity.svg',
	vscode: '/assets/marketing/postmovo/clients/vscode.svg'
} as const;
export const clientIconSrc = (icon: string): string =>
	Object.entries(clients).find(([key]) => key === icon)?.[1] ?? clients.claude;
