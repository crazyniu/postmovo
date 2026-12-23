import assert from "node:assert/strict";
import { mkdtemp, readFile, rm, writeFile } from "node:fs/promises";
import os from "node:os";
import path from "node:path";
import test from "node:test";

import { indexablePaths } from "../apps/marketing/src/routes/_postmovo/site.ts";
import { marketingRouteManifest } from "../packages/social-images/src/index.js";
import {
  discoveryDocument,
  generateAgentSurface,
  productionProjections,
} from "./generate-agent-surfaces.mjs";

const page = (title, description, canonical, body) => `<!doctype html>
<html><head>
<title>${title}</title>
<meta name="description" content="${description}">
<link rel="canonical" href="${canonical}">
<link rel="alternate" type="text/markdown" href="${canonical}.md">
<link rel="alternate" type="text/plain" href="https://postmovo.com/llms.txt">
</head><body><main><h1>${title}</h1><p>${body}</p></main></body></html>`;

test("the marketing indexes name PostMovo and only the pages the sitemap lists", () => {
  const { discovery, listed, corpus } = productionProjections.marketing;
  const document = discoveryDocument(discovery);
  assert.match(document, /^# PostMovo$/mu);
  assert.doesNotMatch(`${document}\n${corpus.title}`, /OpenPost/u);

  const pathOf = (url) => new URL(url).pathname.replace(/\.md$/u, "").replace(/^\/index$/u, "/");
  const linked = [...discovery.links, ...discovery.sections.flatMap((section) => section.links)]
    .map((link) => link.url)
    .filter((url) => !new URL(url).pathname.startsWith("/docs/"))
    .map(pathOf);
  const english = marketingRouteManifest
    .map((route) => route.path)
    .filter((route) => indexablePaths.has(route));
  assert.deepEqual(linked.toSorted(), english.toSorted());

  // The comparison above already holds every page that is served but kept out of the sitemap
  // (a topic with a single post, when the blog has one). An upstream page is not listed either.
  assert.equal(listed({ path: "/about" }), false);
  assert.equal(listed({ path: "/pricing" }), true);
});

test("the full-text file names the blog's pages and holds the text of the others", () => {
  const { summarized } = productionProjections.marketing.corpus;
  const named = marketingRouteManifest
    .map((route) => route.path)
    .filter((route) => summarized.matches({ path: route }));
  assert.ok(named.includes("/blog"));
  assert.ok(named.some((route) => route.startsWith("/blog/topic/")));
  for (const route of ["/", "/pricing", "/mcp", "/channels", "/agents/claude", "/news"]) {
    assert.equal(summarized.matches({ path: route }), false, route);
  }
});

test("a page the projection does not list keeps its Markdown and leaves the indexes", async () => {
  const directory = await mkdtemp(path.join(os.tmpdir(), "postmovo-agent-surfaces-"));
  try {
    const routes = [
      ["shown", "Shown page", "A page the sitemap lists.", "Only the listed body."],
      ["hidden", "Hidden page", "A page left out of the sitemap.", "Only the hidden body."],
      ["guide", "Guide page", "What the guide is about.", "Only the guide's body."],
    ].map(([slug, title, description, body]) => ({
      slug,
      body,
      route: {
        path: `/${slug}`,
        title,
        description,
        canonical: `https://postmovo.com/${slug}`,
        agentDiscovery: { membership: "primary" },
      },
    }));
    for (const { slug, body, route } of routes) {
      await writeFile(
        path.join(directory, `${slug}.html`),
        page(route.title, route.description, route.canonical, body),
      );
    }
    await generateAgentSurface({
      surface: "marketing",
      outputDirectory: directory,
      corpus: {
        title: "Fixture overview",
        surface: "marketing",
        summarized: {
          title: "Guides",
          note: "Follow a link for the text.",
          matches: (route) => route.path === "/guide",
        },
      },
      pages: routes.map(({ slug, route }) => ({
        sourcePath: path.join(directory, `${slug}.html`),
        outputPath: `${slug}.md`,
        route,
      })),
      listed: (route) => route.path !== "/hidden",
      sectionOf: () => "Pages",
      knownCanonicalURLs: routes.map(({ route }) => route.canonical),
      discovery: {
        title: "Fixture",
        description: "Two pages.",
        links: [
          {
            title: "Shown page",
            description: "A page the sitemap lists.",
            url: "https://postmovo.com/shown.md",
          },
        ],
      },
    });
    const read = (file) => readFile(path.join(directory, file), "utf8");
    assert.match(await read("hidden.md"), /Only the hidden body\./u);
    const sitemap = await read("sitemap.md");
    assert.match(sitemap, /^## Pages$/mu);
    assert.match(sitemap, /\[Shown page\]\(https:\/\/postmovo\.com\/shown\.md\)/u);
    assert.doesNotMatch(sitemap, /Hidden page/u);
    const corpus = await read("llms-full.txt");
    assert.match(corpus, /Only the listed body\./u);
    assert.doesNotMatch(corpus, /hidden/iu);
    // A summarized page keeps its text in its own file and has one line here.
    assert.match(await read("guide.md"), /Only the guide's body\./u);
    assert.match(
      corpus,
      /^## Guides\n\nFollow a link for the text\.\n\n- \[Guide page\]\(https:\/\/postmovo\.com\/guide\.md\): What the guide is about\.$/mu,
    );
    assert.doesNotMatch(corpus, /Only the guide's body\./u);
  } finally {
    await rm(directory, { recursive: true, force: true });
  }
});
