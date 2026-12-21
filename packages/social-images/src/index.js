import { browserExtensions } from "./extensions.js";
export { browserExtensions } from "./extensions.js";
import { counterPlatforms } from "./counter-platforms.js";
export { counterPlatforms } from "./counter-platforms.js";
import { previewTools } from "./preview-tools.js";
export { previewTools } from "./preview-tools.js";
import { marketingGuides } from "./guides.js";
import { mediaTools } from "./media-tools.js";
export {
  mediaTools,
  imageConversions,
  imageFormats,
  mediaConversionTools,
  mediaToolThumbnailTone,
  videoFormats,
  audioFormats,
} from "./media-tools.js";
export { marketingGuides } from "./guides.js";
import {
  postmovoAgents,
  postmovoChannels,
  postmovoFeatures,
  postmovoFitTitle,
  postmovoNews,
  postmovoPosts,
  postmovoTopics,
} from "./postmovo-site.js";
import { docsPageCatalog } from "./docs-catalog.js";
import { docsRouteFromPage } from "./docs-route.js";
import {
  isHiddenDocsPage,
  postmovoDocsEntry,
  postmovoDocsText,
  postmovoHiddenDocsRoutes,
} from "./postmovo-docs.js";

export { docsRouteFromPage } from "./docs-route.js";

export const marketingSiteUrl = "https://postmovo.com";
export const docsBasePath = "/docs";
export const docsSiteUrl = `${marketingSiteUrl}${docsBasePath}`;

export function docsPath(pathname = "/") {
  const normalized = pathname === "/" ? "" : `/${pathname.replace(/^\/+/, "")}`;
  return `${docsBasePath}${normalized}`;
}

function trimRoute(pathname) {
  const path = pathname.split(/[?#]/u, 1)[0];
  let start = 0;
  let end = path.length;
  while (path[start] === "/") start++;
  while (end > start && path[end - 1] === "/") end--;
  return path.slice(start, end);
}

export function docsSocialImageKey(route) {
  const routeWithoutBase = route?.startsWith(`${docsBasePath}/`)
    ? route.slice(docsBasePath.length)
    : route === docsBasePath
      ? "/"
      : route;
  return trimRoute(routeWithoutBase ?? "").replaceAll("/", "--") || "home";
}

export function docsSocialImageUrlForRoute(route) {
  return `${docsSiteUrl}/og/${docsSocialImageKey(route)}.png`;
}

function socialImageUrl(entry) {
  const origin = entry.kind === "docs" ? docsSiteUrl : marketingSiteUrl;
  return `${origin}/og/${entry.key}.png`;
}

const platformNames = [
  ["x", "X"],
  ["mastodon", "Mastodon"],
  ["pixelfed", "Pixelfed"],
  ["peertube", "PeerTube"],
  ["lemmy", "Lemmy"],
  ["piefed", "PieFed"],
  ["bluesky", "Bluesky"],
  ["linkedin", "LinkedIn"],
  ["threads", "Threads"],
  ["facebook", "Facebook Pages"],
  ["instagram", "Instagram"],
  ["tiktok", "TikTok"],
  ["youtube", "YouTube"],
  ["pinterest", "Pinterest"],
  ["googlebusiness", "Google Business"],
  ["telegram", "Telegram"],
  ["discord", "Discord"],
  ["devnull", "dev/null"],
];

const toolPages = [
  ...browserExtensions,
  ...previewTools,
  ...mediaTools,
  {
    slug: "social-media-video-editor",
    name: "Social media video editor",
    title: "Free social media video editor - OpenPost Video Editor",
    description:
      "Record or import footage, edit it for four social formats, and export your video without a watermark. Free in your browser, with no account.",
  },
  {
    slug: "social-media-image-editor",
    name: "Social media image editor",
    title: "Free social media image editor - OpenPost Image Editor",
    description:
      "Create social posts, carousel pages, Story slides, and thumbnails in your browser. Free to use, with no account and no watermark.",
  },
  {
    slug: "multi-platform-character-counter",
    name: "Multi-platform character counter",
    title: "Free social media character counter - OpenPost",
    description: `Paste one draft and check it against the character limits and counting rules for ${counterPlatforms.length} social networks at once. Free, with no account.`,
  },
  {
    slug: "post-preview-generator",
    name: "Post preview generator",
    title: "Free social post preview generator - OpenPost",
    description:
      "Preview your social post's text, links, media, and supported formats before you publish. A free post preview generator with no account needed.",
  },
  {
    slug: "thread-splitter",
    name: "Thread splitter",
    title: "Free thread splitter for X, Bluesky & Threads - OpenPost",
    description:
      "Split a long post into numbered parts within each network's character limit. Review, copy, or continue your thread in OpenPost.",
  },
  {
    slug: "fediverse-handle-checker",
    name: "Fediverse handle checker",
    title: "Fediverse and Bluesky handle checker - OpenPost",
    description:
      "Check that a Fediverse or Bluesky handle is written correctly, then choose whether to run a live check. Free in your browser, with no account.",
  },
  {
    slug: "linkedin-text-formatter",
    name: "LinkedIn text formatter",
    title: "LinkedIn text formatter without fake Unicode - OpenPost",
    description:
      "Clean up spacing, shorten paragraphs, and check the length of a LinkedIn post without fake Unicode styles that screen readers struggle with.",
  },
  {
    slug: "best-time-to-post-calculator",
    name: "Timezone posting planner",
    title: "Free timezone posting planner for social media - OpenPost",
    description:
      "Turn your audience's active hours and timezone into a weekly social media posting plan you can reuse. Free in your browser, with no account.",
  },
  {
    slug: "utm-link-builder",
    name: "UTM link builder",
    title: "Free UTM link builder - OpenPost",
    description:
      "Add UTM campaign tags to a link, then copy a clean, trackable URL for your social post. Free in your browser, with no account needed.",
  },
];

// PostMovo: the day the pages reworked together last changed (home, pricing, features, channels).
// A page's `lastModified` is the day its content last changed, written out; nothing computes it.
const postmovoPagesChanged = "2026-12-21";
const newestDate = (items) =>
  items
    .map((item) => item.updated ?? item.date)
    .toSorted()
    .at(-1);

const staticMarketingEntries = [
  {
    path: "/guides",
    key: "guides",
    title: "Social media guides and tool comparisons - OpenPost",
    socialTitle: "Make more of your work. Find a better way.",
    description:
      "Practical guides for solo founders: choose social media tools, turn product updates into posts, and schedule content across platforms.",
    label: "Guides & comparisons",
    kind: "document",
    agentRepresentation: "static",
    agentDiscovery: { membership: "primary" },
    priority: "0.8",
  },
  {
    path: "/comparisons",
    key: "comparisons",
    title: "Compare publishing, image and video tools - OpenPost",
    socialTitle: "Compare your tools. Choose for the job.",
    description:
      "Compare OpenPost with Buffer, Postiz, Metricool, Hootsuite, Photoshop, DaVinci Resolve and Premiere Pro. Sourced costs, limits, and reasons to choose each tool.",
    label: "Comparisons",
    kind: "document",
    agentRepresentation: "static",
    agentDiscovery: { membership: "primary" },
    priority: "0.8",
  },
  ...marketingGuides.map((guide) => ({
    path: `/guides/${guide.slug}`,
    key: `guide-${guide.slug}`,
    title:
      guide.pageTitle ??
      (guide.question.startsWith("OpenPost") ? guide.question : `${guide.question} - OpenPost`),
    socialTitle: guide.question,
    description: guide.socialDescription,
    label: guide.comparison ? "Tool comparison" : "Content guide",
    kind: "document",
    agentRepresentation: "static",
    agentDiscovery: { membership: "primary" },
    priority: "0.7",
    lastModified: guide.reviewedAt,
  })),
  {
    path: "/",
    key: "home",
    title: "PostMovo: Social media scheduler for creators and AI agents",
    socialTitle: "Every channel, one queue.",
    // The same words as the home page's own texts (apps/marketing .../i18n/messages/en/home.ts,
    // `meta`); a marketing test keeps the two alike.
    description: `Schedule posts and videos to ${postmovoChannels.length} social networks from one calendar, by hand or through ChatGPT and Claude. Free for up to 3 channels.`,
    label: "Social media scheduling for creators and small teams",
    kind: "home",
    agentRepresentation: "static",
    agentDiscovery: { membership: "primary" },
    priority: "1.0",
    lastModified: postmovoPagesChanged,
  },
  {
    path: "/pricing",
    key: "pricing",
    title: "PostMovo pricing: free for 3 channels, from $5 per channel",
    socialTitle: "Pay for the channels you use.",
    description:
      "PostMovo is free for up to 3 channels. Essentials starts at $5 and Team at $10 per channel a month, billed yearly, and each extra channel costs less.",
    label: "Pricing",
    kind: "workflow",
    agentRepresentation: "static",
    agentDiscovery: { membership: "primary" },
    priority: "0.9",
    lastModified: postmovoPagesChanged,
  },
  {
    path: "/agencies",
    key: "agencies",
    title: "Social media scheduling for agencies - OpenPost",
    socialTitle: "One workspace per client.",
    description:
      "Give each client a separate OpenPost workspace, let clients approve posts before they are scheduled, and compare what each Hosted plan covers for client work.",
    label: "OpenPost for agencies",
    kind: "workflow",
    agentRepresentation: "static",
    agentDiscovery: { membership: "primary" },
    priority: "0.8",
  },
  {
    path: "/platforms",
    key: "platforms",
    title: "Social platform integrations in OpenPost",
    socialTitle: "Your business. Your channels.",
    description:
      "Find ideas and tools for your next Instagram, LinkedIn, Facebook, TikTok, or YouTube post. Check which channels work with your account.",
    label: `Explore your social channels`,
    kind: "platforms",
    agentRepresentation: "static",
    agentDiscovery: { membership: "primary" },
    priority: "0.9",
  },
  {
    path: "/tools",
    key: "tools",
    title: "Free social media tools, no account needed - OpenPost",
    socialTitle: "Useful social tools. No account required.",
    description:
      "Preview social posts, split threads, format LinkedIn text, edit images and videos, or convert files. Use OpenPost's free browser tools without an account.",
    label: "OpenPost free tools",
    kind: "tools-index",
    agentRepresentation: "static",
    agentDiscovery: { membership: "optional" },
    priority: "0.8",
  },
  {
    path: "/faq",
    key: "faq",
    title: "FAQ: scheduling, free trial and billing - OpenPost",
    socialTitle: "A few answers before you start.",
    description:
      "Get quick answers about making content and scheduling posts in OpenPost, plus how your free trial, billing, and account security work.",
    label: "Frequently asked questions",
    kind: "document",
    agentRepresentation: "static",
    agentDiscovery: { membership: "primary" },
    priority: "0.7",
  },
  {
    path: "/security",
    key: "security",
    title: "Security controls and responsibilities - OpenPost",
    socialTitle: "Your accounts. Your control.",
    description:
      "See how OpenPost encrypts account keys, limits tool access, and protects sign-in sessions, and which security tasks stay with you.",
    label: "Security",
    kind: "security",
    agentRepresentation: "static",
    agentDiscovery: { membership: "primary" },
    priority: "0.7",
  },
  {
    path: "/trust",
    key: "trust",
    title: "Where OpenPost stores your data and who can access it",
    socialTitle: "Where your data goes.",
    description:
      "See where OpenPost Cloud stores your data, which services help run it, who can access it, and how to export or delete your data.",
    label: "Your data in OpenPost",
    kind: "security",
    agentRepresentation: "static",
    agentDiscovery: { membership: "primary" },
    priority: "0.6",
  },
  {
    path: "/about",
    key: "about",
    title: "About OpenPost: who builds it and why",
    socialTitle: "Why OpenPost exists and who runs it.",
    description:
      "Meet the maker behind OpenPost and the idea behind a simpler way to create and schedule content for your business.",
    label: "About OpenPost",
    kind: "document",
    agentRepresentation: "static",
    agentDiscovery: { membership: "primary" },
    priority: "0.7",
  },
  {
    path: "/contact",
    key: "contact",
    title: "Contact PostMovo: support, channel requests and security",
    socialTitle: "Contact PostMovo.",
    description:
      "Reach PostMovo support by email for help with your account, plan or billing, request a new channel, or report a security issue privately.",
    label: "Contact PostMovo",
    kind: "document",
    agentRepresentation: "static",
    agentDiscovery: { membership: "primary" },
    priority: "0.6",
    lastModified: "2026-12-20",
  },
  {
    path: "/changelog",
    key: "changelog",
    title: "OpenPost changelog: new features, improvements and fixes",
    socialTitle: "What changed in OpenPost, in plain language.",
    description:
      "Read what changed in OpenPost in plain language: new tools, improvements, and fixes, with a feed you can follow for future updates.",
    label: "Changelog",
    kind: "document",
    agentRepresentation: "static",
    agentDiscovery: { membership: "unlisted" },
    priority: "0.6",
  },
  {
    path: "/privacy",
    key: "privacy",
    title: "PostMovo Privacy Policy",
    socialTitle: "PostMovo privacy policy.",
    description:
      "How PostMovo uses your account, connected social accounts and content, how it handles YouTube and Google user data, and how to delete your data.",
    label: "Legal",
    kind: "document",
    agentRepresentation: "static",
    agentDiscovery: { membership: "unlisted" },
    priority: "0.4",
    lastModified: "2026-12-19",
  },
  {
    path: "/terms",
    key: "terms",
    title: "PostMovo Terms of Service",
    socialTitle: "PostMovo terms of service.",
    description:
      "Read the terms for PostMovo accounts, connected social accounts, plans and payment, and acceptable use of the service.",
    label: "Legal",
    kind: "document",
    agentRepresentation: "static",
    agentDiscovery: { membership: "unlisted" },
    priority: "0.4",
    lastModified: "2026-12-20",
  },
  {
    path: "/refunds",
    key: "refunds",
    title: "PostMovo Refund Policy",
    socialTitle: "PostMovo refund policy.",
    description:
      "How to cancel a PostMovo plan, when we refund a charge (a first payment within 14 days, billing mistakes, service problems) and how to ask for it.",
    label: "Legal",
    kind: "document",
    agentRepresentation: "static",
    agentDiscovery: { membership: "unlisted" },
    priority: "0.4",
    lastModified: "2026-12-20",
  },
];

const platformEntries = platformNames.map(([slug, name]) => ({
  path: `/platforms/${slug}`,
  key: `platform-${slug}`,
  title: `${name} content and scheduling - OpenPost`,
  socialTitle: name,
  description: `Explore post ideas, editing tools, and posting options for your business on ${name}, and check what OpenPost supports for ${name} accounts.`,
  label: "Channel guide",
  kind: "platform",
  agentRepresentation: "platform",
  agentDiscovery: { membership: "optional", section: "platforms" },
  subject: name,
  platform: slug,
  priority: "0.7",
}));

const previewToolSlugs = new Set(previewTools.map((tool) => tool.slug));

// Preview tool copy is short card text; its search description names the free tool too.
function toolDescription(tool) {
  if (!previewToolSlugs.has(tool.slug)) return tool.description;
  const detail = tool.description[0].toLowerCase() + tool.description.slice(1);
  return `Free ${tool.name}: ${detail} No account needed.`;
}

const toolEntries = toolPages.map((tool) => ({
  path: `/tools/${tool.slug}`,
  key: `tool-${tool.slug}`,
  title: tool.title,
  socialTitle: tool.name,
  description: toolDescription(tool),
  label: "Free browser tool",
  kind: "tool",
  agentRepresentation: "tool",
  agentDiscovery: { membership: "optional", section: "tools" },
  subject: tool.name,
  priority: "0.6",
}));

// PostMovo fork: pages built from the public site catalogue (postmovo-site.js).
const postmovoEntry = (entry) => ({
  kind: "document",
  agentRepresentation: "static",
  agentDiscovery: { membership: "primary" },
  priority: "0.7",
  ...entry,
  // Search results cut a title off past 60 characters, so a long one gives up the brand.
  title: postmovoFitTitle(entry.title),
});
// The agent pages and the MCP page last changed together.
const postmovoAgentPagesChanged = "2026-12-20";
const postmovoEntries = [
  postmovoEntry({
    path: "/agents",
    key: "pm-agents",
    title: "AI agent social media posting - PostMovo",
    socialTitle: "Let your AI agent post for you.",
    description:
      "Connect ChatGPT, Claude, Codex, Cursor and other AI agents to PostMovo over MCP, then draft, schedule and publish to every channel while you approve.",
    label: "AI agents",
    priority: "0.8",
    lastModified: postmovoAgentPagesChanged,
  }),
  postmovoEntry({
    path: "/mcp",
    key: "pm-mcp",
    title: "Social media MCP server for AI agents - PostMovo",
    socialTitle: "One MCP link. Every channel.",
    description:
      "PostMovo's MCP server lets Claude, ChatGPT, Cursor, Codex and any MCP client schedule and publish posts. Paste one URL and sign in; no API key to copy.",
    label: "MCP server",
    priority: "0.8",
    lastModified: postmovoAgentPagesChanged,
  }),
  ...postmovoAgents.map((agent) =>
    postmovoEntry({
      path: `/agents/${agent.slug}`,
      key: `pm-agent-${agent.slug}`,
      title: `Post to social media from ${agent.name} - PostMovo`,
      socialTitle: `${agent.name} + PostMovo.`,
      description: `${agent.tagline} Connect ${agent.name} to PostMovo and schedule posts to YouTube, TikTok and more.`,
      label: `${agent.name} guide`,
      subject: agent.name,
      lastModified: postmovoAgentPagesChanged,
    }),
  ),
  ...postmovoFeatures.map((feature) =>
    postmovoEntry({
      path: `/features/${feature.slug}`,
      key: `pm-feature-${feature.slug}`,
      title: `${feature.title} - PostMovo`,
      socialTitle: `${feature.title}.`,
      description: feature.description,
      label: `${feature.name} feature`,
      priority: "0.8",
      lastModified: postmovoPagesChanged,
    }),
  ),
  postmovoEntry({
    path: "/channels",
    key: "pm-channels",
    title: `Schedule posts to ${postmovoChannels.length} social networks from one calendar - PostMovo`,
    socialTitle: "Every channel, one calendar.",
    description:
      "Schedule posts and videos to YouTube, TikTok, Instagram, Facebook, LinkedIn, X, Threads, Pinterest and more from one calendar.",
    label: "Channels",
    priority: "0.8",
    lastModified: postmovoPagesChanged,
  }),
  ...postmovoChannels.map((channel) =>
    postmovoEntry({
      path: `/channels/${channel.slug}`,
      key: `pm-channel-${channel.slug}`,
      title: `${channel.name} scheduler: ${channel.formats} - PostMovo`,
      socialTitle: `${channel.name} post scheduler.`,
      description: channel.insights
        ? `Schedule ${channel.name} ${channel.formats.toLowerCase()} from one calendar, let your AI agent draft them and see what worked in Insights. Free for 3 channels.`
        : `Schedule ${channel.name} ${channel.formats.toLowerCase()} from one calendar and let your AI agent draft them. Free for up to 3 channels.`,
      label: `${channel.name} scheduler`,
      subject: channel.name,
      platform: channel.slug,
      lastModified: postmovoPagesChanged,
    }),
  ),
  postmovoEntry({
    path: "/news",
    key: "pm-news",
    title: "PostMovo news: product updates and new channels",
    socialTitle: "What's new in PostMovo.",
    description:
      "Product updates from PostMovo: new channels, new features and what changed in the calendar, Insights, Community and the MCP server, in plain words.",
    label: "News",
    lastModified: newestDate(postmovoNews),
  }),
  ...postmovoNews.map((item) =>
    postmovoEntry({
      path: `/news/${item.slug}`,
      key: `pm-news-${item.slug}`,
      title: `${item.title} - PostMovo`,
      socialTitle: item.title,
      description: item.summary,
      label: "News",
      lastModified: item.updated ?? item.date,
      priority: "0.5",
    }),
  ),
  postmovoEntry({
    path: "/blog",
    key: "pm-blog",
    title: "The PostMovo blog: scheduling, AI agents and growth",
    socialTitle: "The PostMovo blog.",
    description:
      "Guides on scheduling with AI agents, posting video to every network, and running your social media from one calendar.",
    label: "Blog",
    lastModified: newestDate(postmovoPosts),
  }),
  ...postmovoPosts.map((post) =>
    postmovoEntry({
      path: `/blog/${post.slug}`,
      key: `pm-blog-${post.slug}`,
      title: `${post.title} - PostMovo`,
      socialTitle: post.title,
      description: post.summary,
      label: "Blog",
      lastModified: post.updated ?? post.date,
      priority: "0.6",
    }),
  ),
  // A topic page exists once a post names the topic.
  ...postmovoTopics
    .filter((topic) => postmovoPosts.some((post) => post.topics.includes(topic.slug)))
    .map((topic) =>
      postmovoEntry({
        path: `/blog/topic/${topic.slug}`,
        key: `pm-topic-${topic.slug}`,
        title: `${topic.title}: guides - PostMovo blog`,
        socialTitle: `${topic.title}.`,
        description: topic.description,
        label: "Blog topic",
        priority: "0.5",
        lastModified: newestDate(postmovoPosts.filter((post) => post.topics.includes(topic.slug))),
      }),
    ),
];

// What a social card shows, for people who cannot see it. A label that only repeats the title is
// left out ("Contact PostMovo. Contact PostMovo.").
function socialImageAlt(entry) {
  const title = /[.?!]$/u.test(entry.socialTitle) ? entry.socialTitle : `${entry.socialTitle}.`;
  const repeats = title.slice(0, -1).toLowerCase() === entry.label.toLowerCase();
  return `${title}${repeats ? "" : ` ${entry.label}.`} PostMovo preview card.`;
}

export const marketingRouteManifest = Object.freeze(
  [...staticMarketingEntries, ...platformEntries, ...toolEntries, ...postmovoEntries].map(
    (entry) => {
      const resolved = {
        ...entry,
        id: `marketing:${entry.key}`,
        canonical: canonicalMarketingUrl(entry.path),
        imageAlt: socialImageAlt(entry),
      };
      return { ...resolved, imageUrl: socialImageUrl(resolved) };
    },
  ),
);

export { marketingRouteManifest as marketingSocialEntries };

const prerenderSections = new Set([
  "/platforms",
  "/tools",
  "/guides",
  "/agents",
  "/features",
  "/channels",
  "/news",
  "/blog",
]);

export function marketingPrerenderEntries(section) {
  const normalizedSection = normalizeMarketingPath(section);
  if (!prerenderSections.has(normalizedSection)) {
    throw new Error(`Unknown marketing prerender section: ${section}`);
  }
  const prefix = `${normalizedSection}/`;
  return marketingRouteManifest.flatMap((entry) => {
    if (!entry.path.startsWith(prefix)) return [];
    const slug = entry.path.slice(prefix.length);
    return slug && !slug.includes("/") ? [{ slug }] : [];
  });
}

const marketingByPath = new Map(marketingRouteManifest.map((entry) => [entry.path, entry]));

export function normalizeMarketingPath(pathname) {
  return `/${trimRoute(pathname ?? "")}`;
}

// Only catalogue-owned public paths are safe analytics dimensions. Unknown
// paths can contain user data and must never be forwarded to analytics.
export function marketingTelemetryPath(pathname) {
  const path = normalizeMarketingPath(pathname);
  return marketingByPath.has(path) ? path : "/unknown";
}

export function canonicalMarketingUrl(pathname) {
  const path = normalizeMarketingPath(pathname);
  return path === "/" ? marketingSiteUrl : `${marketingSiteUrl}${path}`;
}

export function marketingAgentMarkdownUrl(entry) {
  if (!entry.agentDiscovery) return undefined;
  return entry.path === "/" ? `${marketingSiteUrl}/index.md` : `${entry.canonical}.md`;
}

export function resolveMarketingSocial(pathname) {
  const path = normalizeMarketingPath(pathname);
  const exact = marketingByPath.get(path);
  if (exact) return exact;

  const fallback = marketingByPath.get("/");
  const resolved = {
    ...fallback,
    path,
    canonical: canonicalMarketingUrl(path),
  };
  return { ...resolved, imageUrl: socialImageUrl(resolved) };
}

function docsSectionForRoute(route) {
  if (route === "/") return "PostMovo docs";
  if (route.startsWith("/usage/") || route.startsWith("/guide/what-is")) {
    return "User guide";
  }
  if (route.startsWith("/providers/")) return "Provider guide";
  if (route.startsWith("/installation/")) return "Installation";
  if (route.startsWith("/configuration/")) return "Configuration";
  if (route.startsWith("/operations/")) return "Operations";
  if (route.startsWith("/self-hosting/")) {
    return "Self-hosting";
  }
  if (route.startsWith("/cli/")) return "CLI guide";
  if (route.startsWith("/mcp/")) return "MCP guide";
  if (route.startsWith("/development/")) return "Developer docs";
  if (route.startsWith("/reference/")) return "Reference";
  return "PostMovo docs";
}

const docsSectionDescriptions = {
  "PostMovo docs":
    "Learn how to create, adapt, schedule, publish, and track content with PostMovo.",
  "User guide":
    "Use the OpenPost app to manage drafts, destinations, media, schedules, results, and replies.",
  "Provider guide":
    "Check provider setup, supported formats, limits, permissions, and live-test requirements.",
  Installation: "Install OpenPost with the deployment path that fits your server or device.",
  Configuration:
    "Configure OpenPost storage, databases, URLs, providers, updates, and production settings.",
  Operations:
    "Operate OpenPost with clear health checks, logs, backups, upgrades, and recovery steps.",
  "Self-hosting":
    "Run OpenPost as one container with PostgreSQL included and local media by default.",
  "CLI guide": "Use OpenPost from a terminal, script, scheduled job, or CI workflow.",
  "MCP guide": "Connect AI tools to OpenPost without sharing social account credentials.",
  "Developer docs":
    "Understand the OpenPost architecture, API, tests, adapters, jobs, and release workflow.",
  Reference: "Look up OpenPost API, CLI, configuration, and deployment details.",
};

export function docsDescriptionForPage(page) {
  return docsSectionDescriptions[docsSectionForRoute(docsRouteFromPage(page))];
}

export function resolveDocsSocial({ page, title, description }) {
  const route = docsRouteFromPage(page);
  const cleanTitle = title?.trim() || "PostMovo documentation";
  const section = docsSectionForRoute(route);
  const cleanDescription = postmovoDocsText(
    description?.trim() || docsSectionDescriptions[section],
  );
  const key = docsSocialImageKey(route);

  const resolved = {
    id: `docs:${key}`,
    path: route,
    key,
    title: `${cleanTitle} | PostMovo Docs`,
    socialTitle: cleanTitle,
    description: cleanDescription,
    label: section,
    kind: "docs",
    canonical: route === "/" ? docsSiteUrl : `${docsSiteUrl}${route}`,
    imageAlt: `${cleanTitle}. PostMovo documentation social preview.`,
  };
  return { ...resolved, imageUrl: socialImageUrl(resolved) };
}

// PostMovo: the published docs carry its name, and a page under a route it never publishes
// stays out even if an upstream sync brings its file back (`postmovo-docs.js`).
const publishedDocsCatalog = docsPageCatalog
  .filter((entry) => !isHiddenDocsPage(entry.page))
  .map(postmovoDocsEntry);

export const docsSocialEntries = Object.freeze(
  publishedDocsCatalog.map((entry) => ({
    ...resolveDocsSocial(entry),
    page: entry.page,
    route: entry.route,
    agentRepresentation: entry.agentRepresentation,
    agentDiscovery: entry.agentDiscovery,
    agentCorpus: entry.agentCorpus,
  })),
);

/**
 * Canonical URLs of the docs routes PostMovo never publishes (`postmovoHiddenDocsRoutes`). Each
 * one, and every page below it, redirects to the docs home.
 */
export const docsUnpublishedCanonicals = Object.freeze(
  postmovoHiddenDocsRoutes.map((route) => `${docsSiteUrl}${route}`),
);

const documentationRoutes = new Set(docsSocialEntries.map((entry) => entry.route));

export function documentationTelemetryPath(pathname) {
  const path = normalizeMarketingPath(pathname);
  const route =
    path === docsBasePath
      ? "/"
      : path.startsWith(`${docsBasePath}/`)
        ? path.slice(docsBasePath.length)
        : path;
  return documentationRoutes.has(route) ? docsPath(route) : `${docsBasePath}/unknown`;
}
