// Every image the PostMovo site ships. Paths are written out in full because the asset
// manifest check (scripts/asset-surfaces.mjs) finds assets by their literal references.
// One mascot per AI agent guide, each in its own material, drawn on a transparent background.
const agentMascots = {
	chatgpt: '/assets/marketing/postmovo/agents/chatgpt.webp',
	claude: '/assets/marketing/postmovo/agents/claude.webp',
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
	'blog-7': '/assets/marketing/postmovo/blog-7.webp',
	'blog-8': '/assets/marketing/postmovo/blog-8.webp',
	'blog-9': '/assets/marketing/postmovo/blog-9.webp',
	'blog-10': '/assets/marketing/postmovo/blog-10.webp',
	'blog-11': '/assets/marketing/postmovo/blog-11.webp',
	'blog-12': '/assets/marketing/postmovo/blog-12.webp',
	'blog-13': '/assets/marketing/postmovo/blog-13.webp',
	'blog-14': '/assets/marketing/postmovo/blog-14.webp',
	'blog-15': '/assets/marketing/postmovo/blog-15.webp',
	'blog-16': '/assets/marketing/postmovo/blog-16.webp',
	'blog-17': '/assets/marketing/postmovo/blog-17.webp',
	'blog-18': '/assets/marketing/postmovo/blog-18.webp',
	'blog-19': '/assets/marketing/postmovo/blog-19.webp',
	'blog-20': '/assets/marketing/postmovo/blog-20.webp',
	'blog-21': '/assets/marketing/postmovo/blog-21.webp',
	'blog-22': '/assets/marketing/postmovo/blog-22.webp',
	'blog-23': '/assets/marketing/postmovo/blog-23.webp',
	'blog-24': '/assets/marketing/postmovo/blog-24.webp',
	'blog-25': '/assets/marketing/postmovo/blog-25.webp',
	'blog-26': '/assets/marketing/postmovo/blog-26.webp',
	'blog-27': '/assets/marketing/postmovo/blog-27.webp',
	'blog-28': '/assets/marketing/postmovo/blog-28.webp',
	'blog-29': '/assets/marketing/postmovo/blog-29.webp',
	'blog-30': '/assets/marketing/postmovo/blog-30.webp',
	'blog-31': '/assets/marketing/postmovo/blog-31.webp',
	'blog-32': '/assets/marketing/postmovo/blog-32.webp',
	'blog-33': '/assets/marketing/postmovo/blog-33.webp',
	'blog-34': '/assets/marketing/postmovo/blog-34.webp',
	'blog-35': '/assets/marketing/postmovo/blog-35.webp',
	'blog-36': '/assets/marketing/postmovo/blog-36.webp',
	'blog-37': '/assets/marketing/postmovo/blog-37.webp',
	'blog-38': '/assets/marketing/postmovo/blog-38.webp',
	'blog-39': '/assets/marketing/postmovo/blog-39.webp',
	'blog-40': '/assets/marketing/postmovo/blog-40.webp',
	'blog-41': '/assets/marketing/postmovo/blog-41.webp',
	'blog-42': '/assets/marketing/postmovo/blog-42.webp',
	'news-1': '/assets/marketing/postmovo/news-1.webp',
	'news-2': '/assets/marketing/postmovo/news-2.webp',
	'news-3': '/assets/marketing/postmovo/news-3.webp',
	'news-4': '/assets/marketing/postmovo/news-4.webp',
	'news-5': '/assets/marketing/postmovo/news-5.webp',
	'news-6': '/assets/marketing/postmovo/news-6.webp'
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

// Portraits of the blog's pen names (postmovoAuthors): generated pictures, not real people.
const authors = {
	'maya-lindqvist': '/assets/marketing/postmovo/authors/maya-lindqvist.webp',
	'daniel-okafor': '/assets/marketing/postmovo/authors/daniel-okafor.webp',
	'sofia-marchetti': '/assets/marketing/postmovo/authors/sofia-marchetti.webp',
	'kenji-watanabe': '/assets/marketing/postmovo/authors/kenji-watanabe.webp',
	'priya-nair': '/assets/marketing/postmovo/authors/priya-nair.webp',
	'lucas-ferreira': '/assets/marketing/postmovo/authors/lucas-ferreira.webp',
	'hannah-becker': '/assets/marketing/postmovo/authors/hannah-becker.webp',
	'omar-haddad': '/assets/marketing/postmovo/authors/omar-haddad.webp',
	'chloe-tremblay': '/assets/marketing/postmovo/authors/chloe-tremblay.webp',
	'tomasz-kowalski': '/assets/marketing/postmovo/authors/tomasz-kowalski.webp',
	'aisha-rahman': '/assets/marketing/postmovo/authors/aisha-rahman.webp',
	'ethan-brooks': '/assets/marketing/postmovo/authors/ethan-brooks.webp',
	'mei-lin-chen': '/assets/marketing/postmovo/authors/mei-lin-chen.webp',
	'mateo-alvarez': '/assets/marketing/postmovo/authors/mateo-alvarez.webp',
	'nora-eriksen': '/assets/marketing/postmovo/authors/nora-eriksen.webp',
	'kwame-mensah': '/assets/marketing/postmovo/authors/kwame-mensah.webp',
	'elena-petrova': '/assets/marketing/postmovo/authors/elena-petrova.webp',
	'arjun-mehta': '/assets/marketing/postmovo/authors/arjun-mehta.webp',
	'zoe-papadakis': '/assets/marketing/postmovo/authors/zoe-papadakis.webp',
	'liam-oconnor': '/assets/marketing/postmovo/authors/liam-oconnor.webp'
} as const;
export const authorSrc = (slug: string): string =>
	Object.entries(authors).find(([key]) => key === slug)?.[1] ?? authors['maya-lindqvist'];
