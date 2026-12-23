import AxeBuilder from "@axe-core/playwright";
import { expect, test } from "@playwright/test";

import { publicPaths } from "../../apps/marketing/src/routes/_postmovo/site.ts";

// One page of each layout; the pages of a kind differ in their texts only.
const layouts = [
  "/",
  "/pricing",
  "/features/publish",
  "/channels",
  "/channels/instagram",
  "/agents",
  "/agents/claude",
  "/mcp",
  "/blog",
  "/news",
  "/contact",
  "/privacy",
  "/de",
];

test("every public page answers", async ({ request }) => {
  expect(publicPaths.size).toBeGreaterThan(80);
  const failed: string[] = [];
  const queue = [...publicPaths];
  await Promise.all(
    Array.from({ length: 8 }, async () => {
      for (let path = queue.pop(); path !== undefined; path = queue.pop()) {
        const response = await request.get(path);
        if (response.status() !== 200) failed.push(`${path}: ${response.status()}`);
      }
    }),
  );
  expect(failed).toEqual([]);
});

for (const path of layouts) {
  test(`${path} fits a phone and passes the accessibility check`, async ({ page }) => {
    await page.emulateMedia({ reducedMotion: "reduce" });
    await page.setViewportSize({ width: 320, height: 800 });
    await page.goto(path);
    await expect(page.getByRole("heading", { level: 1 })).toHaveCount(1);
    expect(
      await page.evaluate(() => document.documentElement.scrollWidth - innerWidth),
    ).toBeLessThanOrEqual(0);
    const { violations } = await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa"]).analyze();
    expect(
      violations.map(({ id, nodes }) => `${id}: ${nodes.map((node) => node.target).join(", ")}`),
    ).toEqual([]);
  });
}

test("visitors reach sign-in, sign-up and the documentation from the header", async ({ page }) => {
  await page.goto("/");
  const header = page.locator("header").first();
  await expect(header.locator('a[href^="https://app.postmovo.com/login"]')).toHaveCount(1);
  await expect(header.locator('a[href^="https://app.postmovo.com/register"]')).toHaveCount(1);
  await expect(header.locator('a.pm-nav-docs[href="https://postmovo.com/docs"]')).toBeVisible();
  await page.goto("/docs");
  await expect(page.getByRole("heading", { name: "PostMovo docs" })).toBeVisible();
});

test("endless animations pause while they are off the screen", async ({ page }) => {
  await page.emulateMedia({ reducedMotion: "no-preference" });
  await page.goto("/agents/claude");
  const running = () =>
    page
      .locator(".pm-hstage-art")
      .evaluate(
        (art) =>
          art.getAnimations({ subtree: true }).filter(({ playState }) => playState === "running")
            .length,
      );
  await expect.poll(running).toBeGreaterThan(0);
  await page.evaluate(() => scrollTo({ top: document.body.scrollHeight, behavior: "instant" }));
  await expect.poll(running).toBe(0);
  await page.evaluate(() => scrollTo({ top: 0, behavior: "instant" }));
  await expect.poll(running).toBeGreaterThan(0);
});

test("a page file lost to a new deployment reloads the page once", async ({ page }) => {
  let documents = 0;
  let failedImports = 0;
  page.on("request", (request) => {
    if (request.isNavigationRequest() && request.frame() === page.mainFrame()) documents++;
  });
  await page.route("**/_app/immutable/nodes/*.js", async (route) => {
    // The root layout and error page load eagerly; only the page's own file is missing, and only
    // until the reload. The recovery's own look at the file (a fetch) finds it.
    const request = route.request();
    const pageNode = !/\/(0|1)\.[^/]+\.js$/u.test(request.url());
    if (pageNode && documents === 1 && request.resourceType() === "script") {
      failedImports++;
      await route.fulfill({ status: 404, body: "Not found" });
      return;
    }
    await route.continue();
  });
  await page.goto("/pricing");
  await expect.poll(() => failedImports).toBeGreaterThan(0);
  await expect.poll(() => documents).toBe(2);
  const monthly = page
    .getByRole("group", { name: "Billing frequency" })
    .getByRole("button", { name: "Monthly" });
  await monthly.click();
  await expect(monthly).toHaveAttribute("aria-pressed", "true");
});

test("old documentation addresses lead to their pages under /docs", async ({ request }) => {
  const response = await request.get("/guides/quickstart", { maxRedirects: 0 });
  expect(response.status()).toBe(301);
  expect(new URL(response.headers().location ?? "", response.url()).pathname).toBe(
    "/docs/guides/quickstart",
  );
});
