// PostMovo publishes only the pages in its own list. An upstream sync can bring back a page that
// states facts about OpenPost, so composing the public site fails when the build holds one.

import { readdir, readFile, stat, writeFile } from "node:fs/promises";
import path from "node:path";

import { publicPaths } from "../apps/marketing/src/routes/_postmovo/site.ts";
import { splitMarketingListPage } from "../packages/social-images/src/index.js";

// Roots the page list does not describe: the documentation and the pages' own bundles.
const otherRoots = new Set(["docs", "_app", "assets"]);
// Pages no route names: the error page and the Markdown list of indexed pages.
const otherPages = new Set(["404.html", "sitemap.md"]);
// Skills for AI agents, written by public-agent-discovery.mjs; files, not pages.
const agentSkill = /^\.well-known\/agent-skills\/[^/]+\/SKILL\.md$/u;

const pageFile = /(?:\.html|\.md|\/__data\.json)$/u;

function routeOf(file) {
  return `/${file.replace(pageFile, "").replace(/(?:^|\/)index$/u, "")}`;
}

// The blog and its topics go on at `<list>/page/<n>`; no other page has further pages.
const blogList = /^\/blog(?:\/topic\/[^/]+)?$/u;

function isPublic(route) {
  if (publicPaths.has(route)) return true;
  const { path: list, page } = splitMarketingListPage(route);
  return page > 1 && blogList.test(list) && publicPaths.has(list);
}

async function exists(target) {
  try {
    await stat(target);
    return true;
  } catch (error) {
    if (error.code === "ENOENT") return false;
    throw error;
  }
}

// A link survives when the file it names is published.
async function publishes(outputDirectory, target) {
  const clean = target.replace(/[?#].*$/u, "");
  if (clean === "/") return true;
  const wildcard = clean.search(/[*:]/u);
  if (wildcard >= 0) {
    return exists(path.join(outputDirectory, clean.slice(0, clean.lastIndexOf("/", wildcard))));
  }
  for (const candidate of [clean, `${clean}.html`, `${clean}/index.html`]) {
    if (await exists(path.join(outputDirectory, candidate))) return true;
  }
  return false;
}

/** Fails when the composed site holds a page PostMovo does not list as public. */
export async function assertPublicPages(outputDirectory) {
  const files = await readdir(outputDirectory, { recursive: true });
  const extra = files
    .map((entry) => entry.split(path.sep).join("/"))
    .filter((file) => !otherRoots.has(file.split("/")[0]) && pageFile.test(file))
    .filter((file) => !otherPages.has(file) && !agentSkill.test(file) && !isPublic(routeOf(file)));
  if (extra.length > 0) {
    throw new Error(
      `the site holds pages PostMovo does not publish; delete their routes:\n${extra.map((file) => `- ${file}`).join("\n")}`,
    );
  }
}

/** Drops redirects to pages PostMovo's documentation leaves out, and returns how many. */
export async function pruneRedirects(outputDirectory) {
  const target = path.join(outputDirectory, "_redirects");
  const lines = (await readFile(target, "utf8")).split("\n");
  const kept = [];
  for (const line of lines) {
    const [from = "", to] = line.trim().split(/\s+/u);
    // Cloudflare applies redirects before pages, and "/page/*" also matches "/page".
    const page = from.replace(/\/\*$/u, "");
    if (publicPaths.has(page) && (await publishes(outputDirectory, page))) {
      throw new Error(`redirect "${line.trim()}" hides the published page ${page}`);
    }
    if (!to?.startsWith("/") || (await publishes(outputDirectory, to))) kept.push(line);
  }
  await writeFile(target, kept.join("\n"), "utf8");
  return lines.length - kept.length;
}
