import { expect, test } from "@playwright/test";
import AxeBuilder from "@axe-core/playwright";

// Site-level documentation behavior: consent, recovery, and retained routes.
// Analytics stays local; a real collector must never receive test traffic.
test.beforeEach(async ({ context, baseURL }) => {
  const origin = new URL(baseURL!).origin;
  await context.route(
    (url) => url.origin !== origin,
    (route) => route.abort(),
  );
});

test.describe("cookie choices", () => {
  test.use({ storageState: { cookies: [], origins: [] } });

  // The site measures on its own address only, so the local build answers for it here.
  test.beforeEach(async ({ context, baseURL }) => {
    await context.route("https://postmovo.com/**", async (route) => {
      const url = new URL(route.request().url());
      if (url.pathname === "/cdn-cgi/trace") return route.fulfill({ body: "loc=DE\n" });
      return route.fulfill({
        response: await route.fetch({ url: `${new URL(baseURL!).origin}${url.pathname}` }),
      });
    });
  });

  test("Google Analytics waits for a yes where the law asks for one", async ({ page, context }) => {
    const tags: string[] = [];
    await context.route("https://www.googletagmanager.com/**", (route) => {
      tags.push(route.request().url());
      return route.fulfill({ contentType: "text/javascript", body: "" });
    });
    await page.goto("https://postmovo.com/docs/");
    const banner = page.getByTestId("telemetry-consent");
    await expect(banner).toBeVisible();
    expect(tags).toEqual([]);
    await banner.getByRole("button", { name: "Accept", exact: true }).click();
    await expect.poll(() => tags.length).toBe(1);
  });

  test("docs cookie choices work from the keyboard and persist", async ({ page, context }) => {
    await page.emulateMedia({ reducedMotion: "reduce" });
    await page.goto("https://postmovo.com/docs/");
    const banner = page.getByTestId("telemetry-consent");
    await expect(banner).toBeVisible();
    const accessibility = await new AxeBuilder({ page })
      .include('[data-testid="telemetry-consent"]')
      .analyze();
    expect(accessibility.violations).toEqual([]);
    await banner.getByText("More options", { exact: true }).focus();
    await page.keyboard.press("Enter");
    await banner.getByRole("button", { name: "Use cookie-free analytics" }).click();
    await expect(banner).toBeHidden();
    expect(
      (await context.cookies()).find((cookie) => cookie.name === "openpost_analytics")?.value,
    ).toBe("v1%3Acookieless");
    const preferences = page.getByRole("button", { name: "Cookie preferences" });
    await preferences.click();
    await banner.getByRole("button", { name: "Close", exact: true }).click();
    await expect(preferences).toBeFocused();
    await page.keyboard.press("Enter");
    await banner.getByRole("button", { name: "Decline", exact: true }).click();
    await expect(async () => {
      await preferences.click();
      await expect(banner).toBeVisible({ timeout: 500 });
    }).toPass({ timeout: 10_000 });
    await expect(banner.getByRole("button", { name: "Decline", exact: true })).toHaveAttribute(
      "aria-pressed",
      "true",
    );
    await banner.getByRole("button", { name: "Accept", exact: true }).click();
    expect(
      (await context.cookies()).find((cookie) => cookie.name === "openpost_analytics")?.value,
    ).toBe("v1%3Apersistent");
    await page.reload();
    await expect(banner).toBeHidden();
  });
});

test("documentation recovery retains its mounted assets and home action", async ({ page }) => {
  await page.emulateMedia({ reducedMotion: "reduce" });
  await page.setViewportSize({ width: 390, height: 844 });
  const response = await page.goto("/docs/a-missing-section/a-missing-page");
  expect(response?.status()).toBe(404);
  await expect(page.getByRole("heading", { name: "Page not found", exact: true })).toBeVisible();
  const artwork = page.locator("img.op-recovery-art");
  expect(
    await artwork.evaluate((image: HTMLImageElement) => image.complete && image.naturalWidth > 0),
  ).toBe(true);
  await expect(artwork).toHaveAttribute("src", /^\/docs\/assets\//);
  const home = page.getByRole("link", { name: "Back to docs", exact: true });
  await expect(home).toHaveAttribute("href", /^\/docs\/?$/);
  await home.focus();
  await expect(home).toHaveCSS("outline-style", "solid");
  await home.click();
  await expect(page).toHaveURL(/\/docs\/?$/);
});

test.describe("retained routes", () => {
  const socialNetworks = [
    "bluesky",
    "mastodon",
    "pixelfed",
    "peertube",
    "lemmy",
    "piefed",
    "discord",
    "telegram",
    "linkedin",
    "x",
    "facebook",
    "instagram",
    "threads",
    "youtube",
    "tiktok",
    "pinterest",
  ];

  test("moved guides keep their public routes", async ({ request }) => {
    for (const [oldPath, replacement] of [
      ["/guides/automation", "/automate"],
      ["/guides/sdk", "/automate/sdk"],
      ["/guides/cli", "/automate/cli"],
      ["/mcp/tools", "/mcp/mcp-guide"],
    ] as const) {
      const response = await request.get(`/docs${oldPath}`);
      expect(response.ok(), oldPath).toBe(true);
      expect(new URL(response.url()).pathname).toBe(`/docs${replacement}`);
    }
  });

  // PostMovo does not publish self-hosting or the features customers cannot use
  // (`postmovoHiddenDocsRoutes`), so their URLs end at the docs home. The
  // public site drops upstream's older redirects into it (`postmovo-prune-public-site.mjs`).
  test("unpublished guides resolve to the docs home", async ({ request }) => {
    const unpublished = [
      "/docs/self-hosting",
      "/docs/self-hosting/integrations",
      ...socialNetworks.map((network) => `/docs/self-hosting/integrations/${network}`),
      "/docs/self-hosting/integrations/meta-platforms",
      "/docs/guides/mobile-app",
      "/docs/video-editor",
      "/docs/video-editor/timeline",
      "/docs/image-editor",
      "/docs/image-editor/layers",
      "/docs/workflows",
      "/docs/workflows/editor",
      "/docs/guides/studio",
      "/docs/guides/visuals",
      "/docs/guides/screenshot-templates",
      "/docs/guides/messages",
      "/docs/guides/find-people",
      "/docs/mcp/mcp-guide/video-editing",
      "/docs/mcp/mcp-guide/image-editing",
    ];
    for (const path of unpublished) {
      const response = await request.get(path);
      expect(response.ok(), path).toBe(true);
      expect(new URL(response.url()).pathname, path).toMatch(/^\/docs\/?$/u);
    }
  });
});
