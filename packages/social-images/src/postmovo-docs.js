// PostMovo documentation rules.
//
// The docs are upstream OpenPost's MDX, kept as upstream wrote it so syncs stay simple. The docs
// build, the page catalogue and the Markdown copies for agents read these rules instead:
// the product name readers see becomes PostMovo, and the pages PostMovo does not offer are left
// out of the build. Code, commands, package names, environment variables and URLs are never
// rewritten; only prose is.

/** The public name, as in `config/public-brand.json`. */
export const postmovoDocsName = "PostMovo";

/**
 * Routes left out of the published docs, with everything below them.
 * - `/self-hosting`: PostMovo is a hosted service; running it yourself is not offered yet.
 * - `/guides/mobile-app`: describes upstream's mobile app; PostMovo has none.
 * Removing a route here publishes it again, in PostMovo's name.
 */
export const postmovoHiddenDocsRoutes = Object.freeze(["/self-hosting", "/guides/mobile-app"]);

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

// Names other products show, which stay as their makers wrote them: the n8n community package
// labels its node, trigger and credential "OpenPost".
const foreignLabel = /^ (?:node|nodes|trigger|API credential)\b/u;
const n8nPage = /(^|\/)automate\/n8n(\/|$)/u;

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

/**
 * Prose with PostMovo's name. `page` is the content file the text comes from, when known; pages
 * about n8n keep the labels n8n shows.
 */
export function postmovoDocsText(text, page = "") {
  if (typeof text !== "string" || text === "") return text;
  let result = text;
  for (const [pattern, replacement] of phrases) result = result.replace(pattern, replacement);
  const keepApiLabel = n8nPage.test(String(page));
  result = result.replace(productName, (match, offset, whole) => {
    const after = whole.slice(offset + match.length);
    if (foreignLabel.test(after)) return match;
    if (keepApiLabel && /^ API\b/u.test(after)) return match;
    return postmovoDocsName;
  });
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

function rewriteProse(chunk, page) {
  const kept = [];
  const masked = chunk
    .replace(hiddenListItem, "")
    .replace(hiddenElement, "")
    .replace(hiddenLink, "$1")
    .replace(notProse, (match) => {
      kept.push(match);
      return `${openMarker}${kept.length - 1}${closeMarker}`;
    });
  return postmovoDocsText(masked, page).replace(
    new RegExp(`${openMarker}(\\d+)${closeMarker}`, "gu"),
    (_, index) => kept[Number(index)],
  );
}

/**
 * A Markdown or MDX document with PostMovo's name in its prose and without links to hidden
 * pages: a list item or card that only links to one is dropped, any other link keeps its text.
 * Fenced code and everything `notProse` matches stay byte for byte.
 */
export function postmovoDocsMarkdown(markdown, page = "") {
  const lines = String(markdown).split("\n");
  const output = [];
  let prose = [];
  let fence = null;
  const flush = () => {
    if (prose.length === 0) return;
    output.push(rewriteProse(`${prose.join("\n")}\n`, page).replace(/\n$/u, ""));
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
    title: postmovoDocsText(entry.title, entry.page),
    description: postmovoDocsText(entry.description, entry.page),
  };
}
