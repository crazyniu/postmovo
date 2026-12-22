import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import path from "node:path";
import test from "node:test";

import { publicContentSignal, renderPublicRobots } from "../apps/marketing/src/lib/robots.ts";
import { marketingRouteManifest } from "../packages/social-images/src/index.js";

test("public crawler policy explicitly permits search, AI input, and model training", async () => {
  const robots = renderPublicRobots();
  assert.equal(publicContentSignal, "Content-Signal: search=yes, ai-input=yes, ai-train=yes");
  assert.match(robots, /^User-agent: \*$/m);
  assert.match(
    robots,
    /^User-agent: \*\nContent-Signal: search=yes, ai-input=yes, ai-train=yes\nAllow: \/$/m,
  );
  assert.match(robots, /^Allow: \/$/m);
  assert.match(robots, /^Sitemap: https:\/\/postmovo\.com\/sitemap\.xml$/m);
  assert.doesNotMatch(robots, /^Disallow:/m);
  assert.doesNotMatch(robots, /use=reference/u);

  const root = path.resolve(import.meta.dirname, "..");
  for (const [surface, relativeRobots, relativeHeaders] of [
    ["marketing", "apps/marketing/src/lib/robots.ts", "apps/marketing/static/_headers"],
    ["documentation", "apps/docs/public/robots.txt", "apps/docs/public/_headers"],
  ]) {
    const [robotsSource, headers] = await Promise.all([
      readFile(path.join(root, relativeRobots), "utf8"),
      readFile(path.join(root, relativeHeaders), "utf8"),
    ]);
    assert.match(robotsSource, /ai-train=yes/u, `${surface} robots must allow training`);
    assert.doesNotMatch(
      robotsSource,
      /use=reference/u,
      `${surface} must use supported Content Signals fields only`,
    );
    const headerBlocks = new Map();
    let currentPath;
    for (const line of headers.split("\n")) {
      if (line.startsWith("/")) {
        currentPath = line.trim();
        headerBlocks.set(currentPath, []);
      } else if (currentPath && /^\s+\S/u.test(line)) {
        headerBlocks.get(currentPath).push(line.trim());
      }
    }
    assert.ok(
      headerBlocks
        .get("/robots.txt")
        ?.includes("Content-Signal: search=yes, ai-input=yes, ai-train=yes"),
      `${surface} /robots.txt must emit its own response header`,
    );
  }
});

test("every indexable marketing page has a distinct, search-sized title and description", () => {
  const titles = new Set();
  const descriptions = new Set();
  for (const entry of marketingRouteManifest) {
    assert.ok(
      entry.title.length >= 20 && entry.title.length <= 60,
      `${entry.path} title: ${entry.title}`,
    );
    assert.ok(
      entry.description.length >= 95 && entry.description.length <= 160,
      `${entry.path} description (${entry.description.length}): ${entry.description}`,
    );
    assert.doesNotMatch(`${entry.title} ${entry.description} ${entry.imageAlt}`, /\u2014/u);
    titles.add(entry.title);
    descriptions.add(entry.description);
  }
  assert.equal(titles.size, marketingRouteManifest.length);
  assert.equal(descriptions.size, marketingRouteManifest.length);
});
