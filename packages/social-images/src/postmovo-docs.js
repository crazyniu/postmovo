// PostMovo documentation rules.
//
// The published docs (the docs home, `guides/`, `automate/` and `mcp/`) are written for PostMovo
// in place (owner's decision, 2026-12-21). Upstream's sections for the features PostMovo does not
// offer were deleted the same day; any other file that has not been rewritten stays as upstream
// wrote it.
//
// The docs build, the page catalogue and the Markdown copies for agents read these rules for all
// of them: the product name readers see becomes PostMovo, and a page under a route PostMovo
// never publishes is left out of the build. Code, commands, package names, environment variables and URLs are
// never rewritten; only prose is. A rewritten page therefore names upstream only inside code.

/** The public name, as in `config/public-brand.json`. */
export const postmovoDocsName = "PostMovo";

/**
 * Routes PostMovo never publishes, with everything below them. Their upstream pages were deleted
 * on 2026-12-21. The list stays: `apps/docs/public/_redirects` sends these routes to the docs
 * home, and a page an upstream sync brings back under one of them stays out of the build.
 *
 * Most described features PostMovo has removed or does not offer.
 */
export const postmovoHiddenDocsRoutes = Object.freeze([
  // PostMovo is a hosted service; running it yourself is not offered yet.
  "/self-hosting",
  // Describes upstream's mobile app; PostMovo has none.
  "/guides/mobile-app",
  // Studio: the video editor, quick trim and recorder.
  "/video-editor",
  // Studio: the image editor.
  "/image-editor",
  // Automations: workflows and automatic reposts.
  "/workflows",
  // Studio: templates, prompts and voice profiles.
  "/guides/studio",
  // Creative tools: memes and text cards in the composer.
  "/guides/visuals",
  // Creative tools: screenshot templates.
  "/guides/screenshot-templates",
  // Messages: direct messages in the inbox.
  "/guides/messages",
  // Grow: engagement automation.
  "/guides/find-people",
  // Studio: the MCP tools that edit an open video or design, closed with it.
  "/mcp/mcp-guide/video-editing",
  "/mcp/mcp-guide/image-editing",
]);

const docsOrigin = "https://postmovo.com/docs";

function routeOf(value) {
  let route = String(value ?? "").split(/[?#]/u, 1)[0];
  if (route.startsWith(docsOrigin)) route = route.slice(docsOrigin.length) || "/";
  route = route.replace(/\.mdx?$/u, "").replace(/\/index$/u, "");
  if (!route.startsWith("/")) route = `/${route}`;
  return route.length > 1 ? route.replace(/\/+$/u, "") : route;
}

/** Whether a docs route (`/self-hosting/ai`, with or without a hash) is left out. */
export function isHiddenDocsRoute(route) {
  const normalized = routeOf(route);
  return postmovoHiddenDocsRoutes.some(
    (hidden) => normalized === hidden || normalized.startsWith(`${hidden}/`),
  );
}

/** Whether a content file (`self-hosting/ai.mdx`, `self-hosting/meta.json`) is left out. */
export function isHiddenDocsPage(page) {
  const file = String(page).replace(/^\.?\//u, "");
  return isHiddenDocsRoute(`/${file.replace(/\/?meta\.json$/u, "").replace(/\.mdx?$/u, "")}`);
}

/** Whether a link written in the docs points at a page that is left out. */
export function isHiddenDocsHref(href) {
  if (typeof href !== "string") return false;
  if (!href.startsWith("/") && !href.startsWith(docsOrigin)) return false;
  if (href.startsWith("//")) return false;
  return isHiddenDocsRoute(href);
}

// The standalone product name: not part of an identifier, a path or a package name.
const productName = /(?<![\w/@.-])OpenPost(?![\w/-])/gu;

// Whole phrases that only make sense for upstream's two editions. Longest first.
const phrases = [
  [/ \(Hosted registration currently uses a waitlist\) or a self-hosted instance/gu, ""],
  [/,? on Hosted or a self-hosted instance/gu, ""],
  [/, on Hosted or self-hosted/gu, ""],
  [/, Hosted or self-hosted/gu, ""],
  [/\bOpenPost Hosted\b/gu, "OpenPost"],
  // A leftover of upstream's domain in link text.
  [/\bopenpo\.st\b/gu, "postmovo.com"],
];

/** Prose with PostMovo's name. */
export function postmovoDocsText(text) {
  if (typeof text !== "string" || text === "") return text;
  let result = text;
  for (const [pattern, replacement] of phrases) result = result.replace(pattern, replacement);
  result = result.replace(productName, postmovoDocsName);
  return result.replace(/\b([Aa])n PostMovo\b/gu, `$1 ${postmovoDocsName}`);
}

const openMarker = "\u{e100}";
const closeMarker = "\u{e101}";

// Parts of a Markdown or MDX line that are not prose: inline code, link and image targets,
// attributes that hold a URL or an identifier, bare URLs and module statements.
const notProse = new RegExp(
  [
    "`+[^`\\n]*`+",
    "\\]\\([^)\\n]*\\)",
    '\\b(?:href|src|darkSrc|poster|captions|icon|mark|id|group|value|type|lang|document|operations|meta)=(?:"[^"]*"|\\{[^}\\n]*\\})',
    "<https?:[^>\\s]+>",
    "https?:\\/\\/[^\\s)>\"'\\]]+",
    "^(?:import|export)\\s.*$",
  ].join("|"),
  "gmu",
);

function escapeRegExp(value) {
  return value.replace(/[.*+?^${}()|[\]\\]/gu, "\\$&");
}

const hiddenTarget = `(?:${escapeRegExp(docsOrigin)})?(?:${postmovoHiddenDocsRoutes
  .map(escapeRegExp)
  .join("|")})(?:[/#?.][^)\\s"]*)?`;
// A list item that is only a link to a hidden page.
const hiddenListItem = new RegExp(
  `^[ \\t]*[-*+][ \\t]+\\[[^\\]\\n]*\\]\\(${hiddenTarget}\\)[ \\t]*\\n`,
  "gmu",
);
// A card, tile or other element whose `href` is a hidden page.
const hiddenElement = new RegExp(
  `^[ \\t]*<([A-Z][A-Za-z]*)\\b[^>]*?\\bhref="${hiddenTarget}"[^>]*?(?:\\/>|>[\\s\\S]*?<\\/\\1>)[ \\t]*\\n`,
  "gmu",
);
const hiddenLink = new RegExp(`\\[([^\\]]*)\\]\\(${hiddenTarget}\\)`, "gu");
const anyLink = /\[[^\]]*\]\([^)\s]*\)/gu;

// A table row whose links all lead to hidden pages describes something that is left out.
function dropHiddenTableRows(chunk) {
  return chunk
    .split("\n")
    .filter((line) => {
      if (!/^\s*\|/u.test(line)) return true;
      const links = line.match(anyLink) ?? [];
      return links.length === 0 || links.some((link) => link.replace(hiddenLink, "") !== "");
    })
    .join("\n");
}

function rewriteProse(chunk) {
  const kept = [];
  const masked = dropHiddenTableRows(chunk)
    .replace(hiddenListItem, "")
    .replace(hiddenElement, "")
    .replace(hiddenLink, "$1")
    .replace(notProse, (match) => {
      kept.push(match);
      return `${openMarker}${kept.length - 1}${closeMarker}`;
    });
  return postmovoDocsText(masked).replace(
    new RegExp(`${openMarker}(\\d+)${closeMarker}`, "gu"),
    (_, index) => kept[Number(index)],
  );
}

/**
 * A Markdown or MDX document with PostMovo's name in its prose and without links to hidden
 * pages: a list item or card that only links to one is dropped, and so is a table row whose
 * links all do; any other link keeps its text.
 * Fenced code and everything `notProse` matches stay byte for byte.
 */
export function postmovoDocsMarkdown(markdown) {
  const lines = String(markdown).split("\n");
  const output = [];
  let prose = [];
  let fence = null;
  const flush = () => {
    if (prose.length === 0) return;
    output.push(rewriteProse(`${prose.join("\n")}\n`).replace(/\n$/u, ""));
    prose = [];
  };
  for (const line of lines) {
    const marker = line.match(/^\s*(`{3,}|~{3,})/u)?.[1];
    if (fence) {
      output.push(line);
      if (marker && marker[0] === fence[0] && marker.length >= fence.length) fence = null;
      continue;
    }
    if (marker) {
      flush();
      fence = marker;
      output.push(line);
      continue;
    }
    prose.push(line);
  }
  flush();
  return output.join("\n");
}

/** A catalogue entry (`title`, `description`, …) with PostMovo's name. */
export function postmovoDocsEntry(entry) {
  return {
    ...entry,
    title: postmovoDocsText(entry.title),
    description: postmovoDocsText(entry.description),
  };
}

// What search engines show for a page. In the docs' own sidebar "Tags" says enough; in a list of
// results from many sites it does not, and an example and its API page may not share one title.
const searchTitles = {
  "/": "PostMovo docs: guides, API, CLI and MCP",
  "/api-reference": "Social media API reference",
  "/api-reference/analytics/export-analytics": "Export analytics as CSV, Excel or JSON (API)",
  "/api-reference/analytics/get-analytics-overview": "Get content analytics (API)",
  "/api-reference/analytics/get-publication-analytics": "Get the numbers of one post (API)",
  "/api-reference/channels/list-accounts": "List connected channels (API)",
  "/api-reference/channels/lookup-account-mentions": "Find an account to mention (API)",
  "/api-reference/comments/get-engagement-item": "Read a comment and its thread (API)",
  "/api-reference/comments/mark-engagement-read": "Mark all comments read (API)",
  "/api-reference/ideas/create-idea-group": "Add an Ideas column (API)",
  "/api-reference/ideas/create-scratchpad-draft": "Create a draft from an idea (API)",
  "/api-reference/ideas/create-scratchpad-item": "Save an idea (API)",
  "/api-reference/ideas/delete-idea-group": "Delete an Ideas column (API)",
  "/api-reference/ideas/delete-scratchpad-item": "Delete an idea (API)",
  "/api-reference/ideas/get-idea-board": "Read the Ideas board (API)",
  "/api-reference/ideas/get-scratchpad-item": "Get an idea (API)",
  "/api-reference/ideas/list-scratchpad": "List and search ideas (API)",
  "/api-reference/ideas/place-ideas": "Order the ideas of a column (API)",
  "/api-reference/ideas/update-idea-group": "Rename an Ideas column (API)",
  "/api-reference/ideas/update-scratchpad-item": "Update an idea (API)",
  "/api-reference/media/complete-media-upload-session": "Complete a media upload (API)",
  "/api-reference/media/delete-media": "Move media to Trash (API)",
  "/api-reference/media/get-media-usage": "List posts that use a file (API)",
  "/api-reference/media/prepare-media-image": "Fit an image to a channel (API)",
  "/api-reference/media/sign-media-upload-session-parts": "Sign multipart upload URLs (API)",
  "/api-reference/posts/retry-failed-publication-renditions": "Retry every failed channel (API)",
  "/api-reference/tags/delete-tag": "Delete a tag (API)",
  "/api-reference/tags/list-tag-assignments": "List what carries which tags (API)",
  "/api-reference/tags/list-tags": "List tags with their counts (API)",
  "/api-reference/webhooks/renew-webhook-secret": "Make a new webhook signing secret (API)",
  "/api-reference/webhooks/resend-webhook-delivery": "Resend a webhook delivery (API)",
  "/api-reference/webhooks/test-webhook": "Send a webhook test event (API)",
  "/automate/analytics": "Read social media metrics with the API",
  "/automate/character-limits": "Character limits of every network",
  "/automate/comments": "Read and answer comments with the API",
  "/automate/ideas": "Save post ideas with the API",
  "/automate/pagination": "Page through API lists",
  "/automate/queue": "Queues and posting times in the API",
  "/automate/tags": "Tag posts and ideas with the API",
  "/examples": "Social media API examples",
  "/guides": "Guides to scheduling social media",
  "/guides/media-limits": "Image and video limits of every network",
  "/guides/notifications": "Choose your PostMovo notifications",
  "/guides/settings": "Find a setting in PostMovo",
  "/guides/troubleshooting": "Fix a failed post, channel or upload",
  "/mcp/other-ai-tools": "Connect any other AI tool over MCP",
};

/** The page title search results and link previews show. The page's own heading stays short. */
export function postmovoDocsSearchTitle(route, title) {
  const chosen = searchTitles[route];
  if (chosen) return chosen;
  if (/^\/api-reference\/.+\/./u.test(route)) return `${title} (API)`;
  if (/^\/examples\/./u.test(route)) return `${title}: API example`;
  return title;
}

const searchDescriptions = {
  "/automate/cli/reference":
    "Every command and flag of the PostMovo CLI, with what each one does: sign in, list channels, write, schedule and publish posts, and read results.",
  "/guides/media-limits":
    "How large an image or video may be on each social network PostMovo posts to, which file types it takes, and what happens when a file is too big.",
  "/mcp/mcp-guide/tool-reference":
    "Every tool of the PostMovo MCP server, what it does and the access it needs: read channels and posts, write drafts, schedule, publish and reply.",
};
/** Search results cut a description off after about this many letters. */
const descriptionLimit = 160;
const apiReferenceEnding =
  "Parameters, request body, responses and code examples for the PostMovo REST API.";

/** The description search results show: a short or long one of the API reference is evened out. */
export function postmovoDocsSearchDescription(route, description) {
  const chosen = searchDescriptions[route];
  if (chosen) return chosen;
  const text = String(description ?? "")
    .replace(/\s+/gu, " ")
    .trim();
  if (!route.startsWith("/api-reference/")) return text;
  let kept = "";
  for (const sentence of text.match(/[^.;]+(?:[.;](?=\s|$)|\.(?=\S)|;|$)/gu) ?? []) {
    if ((kept + sentence).trimEnd().length > descriptionLimit) break;
    kept += sentence;
  }
  kept = kept.trim().replace(/;$/u, ".");
  const longer = `${kept} ${apiReferenceEnding}`;
  return longer.length <= descriptionLimit && !kept.includes("REST API") ? longer : kept || text;
}
