import assert from "node:assert/strict";
import { access, mkdtemp, mkdir, readFile, writeFile } from "node:fs/promises";
import os from "node:os";
import path from "node:path";
import test from "node:test";

import { prunePublicSite } from "./postmovo-prune-public-site.mjs";

async function published(root, file) {
  return access(path.join(root, file)).then(
    () => true,
    () => false,
  );
}

test("keeps PostMovo's pages and removes OpenPost's pages, indexes and the rules that name them", async () => {
  const root = await mkdtemp(path.join(os.tmpdir(), "postmovo-prune-"));
  const files = {
    "index.html": "home",
    "index.md": "home Markdown",
    "404.html": "not found",
    "pricing.html": "pricing",
    "ja.html": "home in Japanese",
    "zh-tw/pricing.html": "pricing in Traditional Chinese",
    "ja/features/publish.html": "a feature in Japanese",
    "de/channels.html": "the channels in German",
    "de/channels/youtube.html": "a channel in German",
    "ja/features/about.html": "not a feature",
    "ja/about.html": "an OpenPost page under a language",
    "xx.html": "not a language of the site",
    "about.html": "OpenPost about",
    "about.md": "OpenPost about Markdown",
    "guides/openpost-vs-buffer.html": "guide",
    "changelog/__data.json": "{}",
    "llms-full.txt": "OpenPost overview",
    "auth.md": "OpenPost auth",
    ".well-known/ard.json": "{}",
    ".well-known/brand-facts.json": "{}",
    "og/about.png": "card",
    "og/pricing.png": "card",
    "docs/about.html": "documentation page",
    _headers: [
      "/",
      '  Link: </auth.md>; rel="describedby", </llms.txt>; rel="describedby", <https://postmovo.com/docs>; rel="service-doc"',
      "/about",
      "  Vary: Accept",
      "/pricing",
      "  Vary: Accept",
      "/guides/*.md",
      "  X-Robots-Tag: noindex",
      "/docs/*",
      "  Vary: Accept",
      "",
    ].join("\n"),
    _redirects: "/company /about 301\n/features /#features 301\n/workflows /docs/workflows 301\n",
  };
  for (const [file, content] of Object.entries(files)) {
    await mkdir(path.dirname(path.join(root, file)), { recursive: true });
    await writeFile(path.join(root, file), content);
  }
  await mkdir(path.join(root, "docs/workflows"));
  await writeFile(path.join(root, "docs/workflows/index.html"), "workflows");

  await prunePublicSite(root);

  for (const file of [
    "index.html",
    "index.md",
    "404.html",
    "pricing.html",
    "ja.html",
    "zh-tw/pricing.html",
    "ja/features/publish.html",
    "de/channels.html",
    "de/channels/youtube.html",
    "og/pricing.png",
    ".well-known/brand-facts.json",
    "docs/about.html",
  ]) {
    assert.equal(await published(root, file), true, `${file} stays`);
  }
  for (const file of [
    "ja/about.html",
    "ja/features/about.html",
    "xx.html",
    "about.html",
    "about.md",
    "guides",
    "changelog",
    "llms-full.txt",
    "auth.md",
    ".well-known/ard.json",
    "og/about.png",
  ]) {
    assert.equal(await published(root, file), false, `${file} is removed`);
  }

  assert.equal(
    await readFile(path.join(root, "_headers"), "utf8"),
    [
      "/",
      '  Link: </llms.txt>; rel="describedby", <https://postmovo.com/docs>; rel="service-doc"',
      "/pricing",
      "  Vary: Accept",
      "/docs/*",
      "  Vary: Accept",
      "",
    ].join("\n"),
  );
  assert.equal(
    await readFile(path.join(root, "_redirects"), "utf8"),
    "/features /#features 301\n/workflows /docs/workflows 301\n",
  );

  const index = await readFile(path.join(root, "llms.txt"), "utf8");
  assert.match(index, /^# PostMovo\n/u);
  assert.match(index, /\(https:\/\/postmovo\.com\/pricing\.md\)/u);
  assert.doesNotMatch(index, /about\.md|OpenPost/u);
  // Translated pages are published but have no Markdown twin to list.
  assert.doesNotMatch(index, /postmovo\.com\/(?:ja|zh-tw)\b/u);
});

test("rejects a redirect that would replace a published page", async () => {
  const root = await mkdtemp(path.join(os.tmpdir(), "postmovo-prune-"));
  await writeFile(path.join(root, "pricing.html"), "pricing");
  await writeFile(path.join(root, "_headers"), "");
  await writeFile(path.join(root, "_redirects"), "/pricing/* /docs/billing/:splat 301\n");

  await assert.rejects(prunePublicSite(root), /hides the published page \/pricing/u);
});
