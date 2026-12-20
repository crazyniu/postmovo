#!/usr/bin/env bun

// PostMovo publishes only the pages in its own allowlist. The marketing build still prerenders
// OpenPost's pages (about, trust, guides, free tools) and agent indexes built from them, which state
// facts that are not true for PostMovo. This step removes them from the composed site.

import { readdir, readFile, rm, rmdir, stat, writeFile } from "node:fs/promises";
import path from "node:path";

import brand from "../config/public-brand.json" with { type: "json" };
import { indexablePaths, publicPaths } from "../apps/marketing/src/routes/_postmovo/site.ts";
import { marketingRouteManifest } from "../packages/social-images/src/index.js";

// Indexes and feeds generated from the whole OpenPost catalogue, and files only its pages use:
// app captures, customer portraits, the upstream repository's star history and free-tool bundles.
const upstreamFiles = [
  "assets/screenshots",
  "assets/marketing/people",
  "assets/marketing/extensions",
  "assets/star-history",
  "image-editor-models",
  "pdfjs",
  "llms-full.txt",
  "sitemap.md",
  "auth.md",
  "changelog.xml",
  ".well-known/ard.json",
  ".well-known/integrations.json",
  ".well-known/agent-skills",
];
// Roots the route allowlist does not describe: the documentation and the pages' own bundles.
const unprunedRoots = new Set(["docs", "_app", "assets"]);
const keptPages = new Set(["404.html"]);

const pageFile = /(?:\.html|\.md|\/__data\.json)$/u;

function routeOf(file) {
  return `/${file.replace(pageFile, "").replace(/(?:^|\/)index$/u, "")}`;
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

async function removeEmptyDirectories(directory) {
  for (const entry of await readdir(directory, { withFileTypes: true })) {
    if (!entry.isDirectory() || unprunedRoots.has(entry.name)) continue;
    const child = path.join(directory, entry.name);
    await removeEmptyDirectories(child);
    if ((await readdir(child)).length === 0) await rmdir(child);
  }
}

function llmsIndex(entries) {
  const lines = [`# ${brand.name}`, "", `> ${brand.shortDescription}`, "", "## Pages", ""];
  for (const entry of entries) {
    const markdown = entry.path === "/" ? "/index.md" : `${entry.path}.md`;
    lines.push(`- [${entry.socialTitle}](${brand.url}${markdown}): ${entry.description}`);
  }
  lines.push("", "## Documentation", "", `- [${brand.name} documentation](${brand.url}/docs)`, "");
  return lines.join("\n");
}

// A rule or link survives when the file it names is still published.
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

async function pruneHeaders(outputDirectory, source) {
  const kept = [];
  let keepRule = true;
  for (const line of source.split("\n")) {
    if (line.startsWith("/")) keepRule = await publishes(outputDirectory, line.trim());
    if (!keepRule && !line.startsWith("#")) continue;
    const link = line.match(/^(\s+Link:\s*)(.+)$/u);
    if (!link) {
      kept.push(line);
      continue;
    }
    const targets = [];
    for (const value of link[2].split(/,\s*(?=<)/u)) {
      const target = value.match(/^<([^>]+)>/u)?.[1];
      if (!target?.startsWith("/") || (await publishes(outputDirectory, target))) {
        targets.push(value);
      }
    }
    if (targets.length > 0) kept.push(`${link[1]}${targets.join(", ")}`);
  }
  return kept.join("\n");
}

async function pruneRedirects(outputDirectory, source) {
  const kept = [];
  for (const line of source.split("\n")) {
    const [from = "", to] = line.trim().split(/\s+/u);
    // Cloudflare applies redirects before pages, and "/page/*" also matches "/page".
    const page = from.replace(/\/\*$/u, "");
    if (publicPaths.has(page) && (await publishes(outputDirectory, page))) {
      throw new Error(`redirect "${line.trim()}" hides the published page ${page}`);
    }
    if (!to?.startsWith("/") || (await publishes(outputDirectory, to))) kept.push(line);
  }
  return kept.join("\n");
}

export async function prunePublicSite(outputDirectory) {
  const removed = [];
  const files = await readdir(outputDirectory, { recursive: true });
  for (const file of files.map((entry) => entry.split(path.sep).join("/"))) {
    if (unprunedRoots.has(file.split("/")[0]) || !pageFile.test(file)) continue;
    if (keptPages.has(file) || publicPaths.has(routeOf(file))) continue;
    removed.push(file);
  }
  removed.push(...upstreamFiles);

  // Social cards drawn for the removed pages.
  const publicEntries = marketingRouteManifest.filter((entry) => publicPaths.has(entry.path));
  const publicImages = new Set(publicEntries.map((entry) => entry.imageUrl));
  for (const entry of marketingRouteManifest) {
    if (publicImages.has(entry.imageUrl) || !entry.imageUrl.startsWith(`${brand.url}/`)) continue;
    removed.push(entry.imageUrl.slice(brand.url.length + 1));
  }

  await Promise.all(
    removed.map((file) => rm(path.join(outputDirectory, file), { recursive: true, force: true })),
  );
  await removeEmptyDirectories(outputDirectory);
  // The index lists what the sitemap lists: thin topic pages are served but not advertised.
  const indexedEntries = publicEntries.filter((entry) => indexablePaths.has(entry.path));
  await writeFile(path.join(outputDirectory, "llms.txt"), llmsIndex(indexedEntries), "utf8");

  for (const [file, prune] of [
    ["_headers", pruneHeaders],
    ["_redirects", pruneRedirects],
  ]) {
    const target = path.join(outputDirectory, file);
    await writeFile(target, await prune(outputDirectory, await readFile(target, "utf8")), "utf8");
  }
  return removed.length;
}
