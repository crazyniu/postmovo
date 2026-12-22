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
  await expect(header.locator('a[href="https://postmovo.com/docs"]').first()).toBeVisible();
  await page.goto("/docs");
  await expect(page.getByRole("heading", { name: "PostMovo docs" })).toBeVisible();
});

test("a page file lost to a new deployment reloads the page once", async ({ page }) => {
  let failedImports = 0;
  let documents = 0;
  page.on("request", (request) => {
    if (request.isNavigationRequest() && request.frame() === page.mainFrame()) documents++;
  });
  await page.route("**/_app/immutable/nodes/*.js", async (route) => {
    // The root layout and error page load eagerly; only the page's own file expires.
    if (!/\/(0|1)\.[^/]+\.js$/u.test(route.request().url()) && failedImports === 0) {
      failedImports++;
      await route.fulfill({ status: 404, body: "Not found" });
      return;
    }
    await route.continue();
  });
  await page.goto("/pricing");
  await expect.poll(() => failedImports).toBe(1);
  await expect.poll(() => documents).toBe(2);
  const monthly = page
    .getByRole("group", { name: "Billing frequency" })
    .getByRole("button", { name: "Monthly" });
  await monthly.click();
  await expect(monthly).toHaveAttribute("aria-pressed", "true");
});

test("old documentation addresses lead to their pages under /docs", async ({ request }) => {
  const response = await request.get("/mcp/claude", { maxRedirects: 0 });
  expect(response.status()).toBe(301);
  expect(new URL(response.headers().location ?? "", response.url()).pathname).toBe(
    "/docs/mcp/claude",
  );
});
