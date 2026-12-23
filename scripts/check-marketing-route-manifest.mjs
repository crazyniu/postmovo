import { existsSync } from "node:fs";
import { readdir, readFile } from "node:fs/promises";
import path from "node:path";
import { fileURLToPath } from "node:url";

import { marketingRouteManifest } from "../packages/social-images/src/index.js";

export const repositoryRoot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");

async function listPageComponents(directory) {
  if (!existsSync(directory)) return [];
  const pages = [];
  for (const entry of await readdir(directory, { withFileTypes: true })) {
    const entryPath = path.join(directory, entry.name);
    if (entry.isDirectory()) {
      pages.push(...(await listPageComponents(entryPath)));
    } else if (entry.isFile() && entry.name === "+page.svelte") {
      pages.push(entryPath);
    }
  }
  return pages;
}

export function marketingPagePattern(routesDirectory, pageComponent) {
  const relativeDirectory = path.relative(routesDirectory, path.dirname(pageComponent));
  if (!relativeDirectory) return "/";
  const segments = relativeDirectory
    .split(path.sep)
    .filter((segment) => !/^\(.+\)$/u.test(segment));
  return `/${segments.join("/")}`;
}

export function routePatternRegex(pattern) {
  if (pattern === "/") return /^\/$/u;
  const expression = pattern
    .split("/")
    .map((segment) => {
      if (/^\[\.\.\.[^\]]+\]$/u.test(segment)) return ".+";
      if (/^\[[^\]]+\]$/u.test(segment)) return "[^/]+";
      return segment.replace(/[.*+?^${}()|[\]\\]/gu, "\\$&");
    })
    .join("/");
  return new RegExp(`^${expression}$`, "u");
}

// PostMovo: a page under a language segment (`[lang=locale]`) is a translation of an English
// page. It owns no manifest entry: the English page it translates does. Returns that page's
// pattern, or undefined for an ordinary page.
export function translatedPagePattern(pattern) {
  const language = /^\/\[[^\]=]+=locale\](?=\/|$)/u;
  if (!language.test(pattern)) return undefined;
  return pattern.replace(language, "") || "/";
}

// PostMovo: `<list>/page/[page]` goes on with a long list (the blog and its topics). It owns no
// manifest entry either: it takes the facts of its list, see `splitMarketingListPage`.
export function continuedListPattern(pattern) {
  return pattern.endsWith("/page/[page]") ? pattern.slice(0, -"/page/[page]".length) : undefined;
}

export async function validateMarketingRouteManifest({
  root = repositoryRoot,
  manifest = marketingRouteManifest,
} = {}) {
  const problems = [];
  const routesDirectory = path.join(root, "apps/marketing/src/routes");
  const pageComponents = await listPageComponents(routesDirectory);
  const allPatterns = pageComponents.map((page) => marketingPagePattern(routesDirectory, page));
  const englishPatterns = allPatterns.filter(
    (pattern) => translatedPagePattern(pattern) === undefined,
  );
  const patterns = englishPatterns.filter((pattern) => continuedListPattern(pattern) === undefined);
  const manifestPaths = manifest.map((entry) => entry.path);
  const manifestPathSet = new Set(manifestPaths);

  if (manifestPathSet.size !== manifestPaths.length) {
    problems.push("marketing route manifest contains duplicate paths");
  }

  for (const pattern of patterns) {
    const expression = routePatternRegex(pattern);
    const matches = manifestPaths.filter((route) => expression.test(route));
    if (matches.length === 0) {
      problems.push(`${pattern} has no canonical manifest entry`);
    }
    if (!pattern.includes("[") && !manifestPathSet.has(pattern)) {
      problems.push(`${pattern} is missing its exact canonical manifest entry`);
    }
  }

  for (const pattern of englishPatterns) {
    const list = continuedListPattern(pattern);
    if (list !== undefined && !patterns.includes(list)) {
      problems.push(`${pattern} continues ${list}, which has no page`);
    }
  }

  for (const pattern of allPatterns) {
    const english = translatedPagePattern(pattern);
    if (english === undefined) continue;
    const pages = routePatternRegex(english);
    if (!patterns.includes(english) || !manifestPaths.some((route) => pages.test(route))) {
      problems.push(`${pattern} translates ${english}, which is not a canonical English page`);
    }
  }

  for (const route of manifestPaths) {
    const owners = patterns.filter((pattern) => routePatternRegex(pattern).test(route));
    if (owners.length !== 1) {
      problems.push(`${route} must resolve to exactly one page pattern; found ${owners.length}`);
    }
  }

  const sitemapSource = await readFile(
    path.join(routesDirectory, "sitemap.xml/+server.ts"),
    "utf8",
  );
  // PostMovo: the sitemap writes each URL with `localizedUrl`, which the canonical links and the
  // language alternates use too; it builds on `marketingSiteUrl`.
  if (
    !sitemapSource.includes("marketingRouteManifest") ||
    !/\b(?:marketingSiteUrl|localizedUrl)\b/u.test(sitemapSource)
  ) {
    problems.push("sitemap must derive URLs from the canonical route manifest");
  }
  if (sitemapSource.includes("const routes =")) {
    problems.push("sitemap must not maintain a second route list");
  }

  return problems;
}

async function main() {
  const problems = await validateMarketingRouteManifest();
  if (problems.length > 0) {
    console.error(
      `Marketing route manifest check failed:\n${problems.map((problem) => `- ${problem}`).join("\n")}`,
    );
    process.exit(1);
  }
  console.log(
    `Validated ${marketingRouteManifest.length} canonical marketing routes against page, sitemap, social-card, and prerender ownership.`,
  );
}

if (import.meta.main) await main();
