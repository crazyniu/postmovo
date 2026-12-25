import assert from "node:assert/strict";
import { mkdtemp, mkdir, readFile, rm, writeFile } from "node:fs/promises";
import os from "node:os";
import path from "node:path";
import test from "node:test";

import { assertPublicPages, pruneRedirects } from "./postmovo-public-site-pages.mjs";

async function site(t, files) {
  const root = await mkdtemp(path.join(os.tmpdir(), "postmovo-site-"));
  t.after(() => rm(root, { recursive: true, force: true }));
  for (const [file, content] of Object.entries(files)) {
    await mkdir(path.dirname(path.join(root, file)), { recursive: true });
    await writeFile(path.join(root, file), content);
  }
  return root;
}

const publicFiles = {
  "index.html": "home",
  "index.md": "home Markdown",
  "404.html": "not found",
  "sitemap.md": "indexed pages",
  ".well-known/agent-skills/postmovo/SKILL.md": "a skill for AI agents",
  "pricing.html": "pricing",
  "ja.html": "home in Japanese",
  "zh-tw/pricing.html": "pricing in Traditional Chinese",
  "de/channels/youtube.html": "a channel in German",
  "docs/about.html": "documentation page",
  "docs/workflows/index.html": "workflows",
};

test("accepts PostMovo's pages in every language and names every other page", async (t) => {
  await assertPublicPages(await site(t, publicFiles));

  const upstream = await site(t, {
    ...publicFiles,
    "about.html": "OpenPost about",
    "ja/about.html": "an OpenPost page under a language",
    "xx.html": "not a language of the site",
    "changelog/__data.json": "{}",
  });
  await assert.rejects(assertPublicPages(upstream), (error) => {
    for (const file of ["about.html", "ja/about.html", "xx.html", "changelog/__data.json"]) {
      assert.match(error.message, new RegExp(`^- ${file}$`, "mu"));
    }
    assert.doesNotMatch(error.message, /pricing|docs\//u);
    return true;
  });
});

test("accepts the further pages of the blog's lists and of nothing else", async (t) => {
  const pages = {
    "blog.html": "the blog",
    "blog/page/2.html": "its second page",
    "blog/page/2/__data.json": "{}",
    "blog/topic/instagram/page/12.html": "a topic's twelfth page",
  };
  await assertPublicPages(await site(t, pages));

  const others = [
    "blog/page/1.html",
    "blog/page/two.html",
    "blog/topic/not-a-topic/page/2.html",
    "pricing/page/2.html",
  ];
  const extra = Object.fromEntries(others.map((file) => [file, "not published"]));
  await assert.rejects(assertPublicPages(await site(t, { ...pages, ...extra })), (error) => {
    assert.deepEqual(
      error.message.match(/^- .+$/gmu)?.toSorted(),
      others.map((file) => `- ${file}`),
    );
    return true;
  });
});

test("drops redirects to pages the site leaves out", async (t) => {
  const root = await site(t, {
    ...publicFiles,
    _redirects:
      "/company /docs/company 301\n/features /#features 301\n/workflows /docs/workflows 301\n/w/* /docs/workflows/:splat 301\n",
  });
  assert.equal(await pruneRedirects(root), 1);
  assert.equal(
    await readFile(path.join(root, "_redirects"), "utf8"),
    "/features /#features 301\n/workflows /docs/workflows 301\n/w/* /docs/workflows/:splat 301\n",
  );
});

test("rejects a redirect that would replace a published page", async (t) => {
  const root = await site(t, {
    "pricing.html": "pricing",
    _redirects: "/pricing/* /docs/billing/:splat 301\n",
  });
  await assert.rejects(pruneRedirects(root), /hides the published page \/pricing/u);
});
