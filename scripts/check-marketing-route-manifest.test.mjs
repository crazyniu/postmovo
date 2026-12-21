import assert from "node:assert/strict";
import test from "node:test";

import { marketingRouteManifest } from "../packages/social-images/src/index.js";

import {
  marketingPagePattern,
  routePatternRegex,
  translatedPagePattern,
  validateMarketingRouteManifest,
} from "./check-marketing-route-manifest.mjs";

test("page components map to canonical route patterns", () => {
  assert.equal(
    marketingPagePattern(
      "/repo/marketing-site/src/routes",
      "/repo/marketing-site/src/routes/+page.svelte",
    ),
    "/",
  );
  assert.equal(
    marketingPagePattern(
      "/repo/marketing-site/src/routes",
      "/repo/marketing-site/src/routes/(public)/tools/[slug]/+page.svelte",
    ),
    "/tools/[slug]",
  );
  assert.equal(routePatternRegex("/tools/[slug]").test("/tools/thread-splitter"), true);
  assert.equal(routePatternRegex("/tools/[slug]").test("/tools/a/nested"), false);
});

test("a page under a language segment translates the English page of the same path", () => {
  assert.equal(translatedPagePattern("/[lang=locale]"), "/");
  assert.equal(translatedPagePattern("/[lang=locale]/pricing"), "/pricing");
  assert.equal(translatedPagePattern("/[lang=locale]/channels/[slug]"), "/channels/[slug]");
  assert.equal(translatedPagePattern("/tools/[slug]"), undefined);
  assert.equal(translatedPagePattern("/pricing"), undefined);
});

test("a translated page needs its English page in the manifest", async () => {
  const problems = await validateMarketingRouteManifest({
    manifest: marketingRouteManifest.filter((entry) => entry.path !== "/pricing"),
  });
  assert.ok(
    problems.includes(
      "/[lang=locale]/pricing translates /pricing, which is not a canonical English page",
    ),
  );
});

test("a translated page with a slug needs English pages of that pattern in the manifest", async () => {
  const problems = await validateMarketingRouteManifest({
    manifest: marketingRouteManifest.filter((entry) => !entry.path.startsWith("/features/")),
  });
  assert.ok(
    problems.includes(
      "/[lang=locale]/features/[slug] translates /features/[slug], which is not a canonical English page",
    ),
  );
});

test("stale manifest routes fail the reverse page check", async () => {
  const problems = await validateMarketingRouteManifest({
    manifest: [...marketingRouteManifest, { ...marketingRouteManifest[0], path: "/removed-page" }],
  });
  assert.ok(problems.includes("/removed-page must resolve to exactly one page pattern; found 0"));
});
