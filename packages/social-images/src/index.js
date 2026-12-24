import {
  postmovoAgents,
  postmovoChannels,
  postmovoFeatures,
  postmovoFitTitle,
  postmovoNews,
  postmovoPosts,
  postmovoTitleWithoutBrand,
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

// PostMovo: the day the pages reworked together last changed (home, pricing, features, channels).
// A page's `lastModified` is the day its content last changed, written out; nothing computes it.
const postmovoPagesChanged = "2026-12-24";
const newestDate = (items) =>
  items
    .map((item) => item.updated ?? item.date)
    .toSorted()
    .at(-1);

const staticMarketingEntries = [
  {
    path: "/",
    key: "home",
    title: "Free social media scheduler and planner - PostMovo",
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
    title: "PostMovo pricing: free for 3 channels, then $6 per channel",
    socialTitle: "Pay for the channels you use.",
    description:
      "PostMovo is free for up to 3 channels. After that, Essentials costs $6 and Team $12 per channel a month, and yearly billing saves 2 months.",
    label: "Pricing",
    kind: "workflow",
    agentRepresentation: "static",
    agentDiscovery: { membership: "primary" },
    priority: "0.9",
    lastModified: postmovoPagesChanged,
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
    lastModified: "2026-12-23",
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
const postmovoAgentPagesChanged = "2026-12-24";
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
  postmovoEntry({
    path: "/features",
    key: "pm-features",
    title: "Social media management tool for small teams - PostMovo",
    socialTitle: "Every feature, one workspace.",
    description:
      "Everything PostMovo does: a content calendar, an ideas board, one comment inbox, analytics and reports, approvals, AI agents and an API.",
    label: "Features",
    priority: "0.8",
    lastModified: postmovoPagesChanged,
  }),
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
    title: `Post to all social media at once: ${postmovoChannels.length} networks - PostMovo`,
    socialTitle: "Every channel, one calendar.",
    description:
      "Write one post, adjust it for each network and schedule it everywhere at once: YouTube, TikTok, Bluesky, Mastodon, Discord, Telegram and more.",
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
      // The Free plan leaves X out.
      description:
        channel.slug === "x"
          ? `Schedule ${channel.name} ${channel.formats.toLowerCase()} from one calendar, let your AI agent draft them and see what worked in Insights. ${channel.name} is part of the paid plans.`
          : channel.insights
            ? `Schedule ${channel.name} ${channel.formats.toLowerCase()} from one calendar, let your AI agent draft them and see what worked in Insights. Free for 3 channels.`
            : `Schedule ${channel.name} ${channel.formats.toLowerCase()} from one calendar and let your AI agent draft them for you. Free for up to 3 channels.`,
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
  [...staticMarketingEntries, ...postmovoEntries].map((entry) => {
    const resolved = {
      ...entry,
      id: `marketing:${entry.key}`,
      canonical: canonicalMarketingUrl(entry.path),
      imageAlt: socialImageAlt(entry),
    };
    return { ...resolved, imageUrl: socialImageUrl(resolved) };
  }),
);

export { marketingRouteManifest as marketingSocialEntries };

const prerenderSections = new Set(["/agents", "/features", "/channels", "/news", "/blog"]);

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

// PostMovo: a long list goes on at `<list>/page/<n>` (the blog and its topics). Those pages are not
// in the manifest: they take their list's facts, and the sitemap names the posts themselves.
const listPagePath = /^(.+)\/page\/([2-9]|[1-9]\d+)$/u;
export function splitMarketingListPage(pathname) {
  const path = normalizeMarketingPath(pathname);
  const match = listPagePath.exec(path);
  return match && marketingByPath.has(match[1])
    ? { path: match[1], page: Number(match[2]) }
    : { path, page: 1 };
}

// Only catalogue-owned public paths are safe analytics dimensions. Unknown
// paths can contain user data and must never be forwarded to analytics.
export function marketingTelemetryPath(pathname) {
  const { path } = splitMarketingListPage(pathname);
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

  const list = splitMarketingListPage(path);
  if (list.page > 1) {
    const { agentDiscovery: _firstPageOnly, ...entry } = marketingByPath.get(list.path);
    return {
      ...entry,
      path,
      canonical: canonicalMarketingUrl(path),
      title: postmovoFitTitle(
        `${postmovoTitleWithoutBrand(entry.title)}, page ${list.page} - PostMovo blog`,
      ),
      description: `Page ${list.page}. ${entry.description}`,
    };
  }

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
// stays out even if an upstream sync brings its file back (`postmovo-docs.js`). The values built
// from the docs catalogue are marked pure, so the marketing pages, which use none of them, do not
// send the catalogue to every visitor.
export const docsSocialEntries = /* @__PURE__ */ (() =>
  Object.freeze(
    docsPageCatalog
      .filter((entry) => !isHiddenDocsPage(entry.page))
      .map(postmovoDocsEntry)
      .map((entry) => ({
        ...resolveDocsSocial(entry),
        page: entry.page,
        route: entry.route,
        agentRepresentation: entry.agentRepresentation,
        agentDiscovery: entry.agentDiscovery,
        agentCorpus: entry.agentCorpus,
      })),
  ))();

/**
 * Canonical URLs of the docs routes PostMovo never publishes (`postmovoHiddenDocsRoutes`). Each
 * one, and every page below it, redirects to the docs home.
 */
export const docsUnpublishedCanonicals = /* @__PURE__ */ (() =>
  Object.freeze(postmovoHiddenDocsRoutes.map((route) => `${docsSiteUrl}${route}`)))();

const documentationRoutes = /* @__PURE__ */ (() =>
  new Set(docsSocialEntries.map((entry) => entry.route)))();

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
