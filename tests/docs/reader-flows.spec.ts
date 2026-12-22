import { test, expect } from "@playwright/test";

test("page options provide working document and assistant links", async ({ page }) => {
  const errors: string[] = [];
  page.on("pageerror", (error) => errors.push(error.message));
  await page.emulateMedia({ reducedMotion: "reduce" });
  for (const [route, title] of [
    ["/docs/mcp/claude", "Connect Claude to PostMovo"],
    ["/docs/guides/quickstart", "Schedule your first social media post"],
  ]) {
    await page.goto(route);
    const trigger = page.getByRole("button", { name: "Open page options" });
    await trigger.focus();
    await page.keyboard.press("Enter");
    for (const [name, origin, parameter] of [
      ["Scira AI", "https://scira.ai", "q"],
      ["ChatGPT", "https://chatgpt.com", "prompt"],
      ["Claude", "https://claude.ai", "q"],
      ["Cursor", "https://cursor.com", "text"],
    ]) {
      const link = page.getByRole("link", { name: new RegExp(`Open in ${name}$`) });
      await expect(link).toBeVisible();
      const href = new URL((await link.getAttribute("href"))!);
      expect(href.origin).toBe(origin);
      expect(href.searchParams.get(parameter)).toContain(`${new URL(page.url()).origin}${route}`);
    }
    const document = await page.request.get(route);
    expect(document.ok()).toBe(true);
    expect(await document.text()).toContain(title);
    const markdown = page.getByRole("link", { name: "View as Markdown" });
    const response = await page.request.get((await markdown.getAttribute("href"))!);
    expect(response.ok()).toBe(true);
    expect(new URL(response.url()).pathname).toBe(`${route}.md`);
    expect(await response.text()).toContain(`# ${title}`);
    await page.keyboard.press("Escape");
    await expect(page.getByRole("link", { name: "Open in ChatGPT" })).not.toBeVisible();
    await expect(trigger).toBeFocused();
  }
  expect(errors).toEqual([]);
});

test("phones switch sections from the sidebar at 320px", async ({ page }) => {
  await page.setViewportSize({ width: 320, height: 844 });
  await page.emulateMedia({ reducedMotion: "reduce" });
  await page.goto("/docs/guides/quickstart");
  await page
    .locator("#nd-subnav")
    .getByRole("button", { name: "Open Sidebar", exact: true })
    .click();
  const sidebar = page.locator("#nd-sidebar-mobile");
  await sidebar.getByRole("button", { name: "Guides" }).click();
  const sections = page.getByRole("dialog");
  for (const name of ["Guides", "Developers", "Examples", "AI assistants", "API reference"]) {
    await expect(sections.getByRole("link", { name: new RegExp(`^${name}`) })).toBeVisible();
  }
  await sections.getByRole("link", { name: /^Developers/ }).click();
  await expect(page).toHaveURL(/\/docs\/automate$/);
  await expect(page.getByRole("heading", { level: 1 })).toHaveText(
    "PostMovo developer docs and social media API",
  );
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(320);
});

test("search filters keep guides, automation, and API reference separate", async ({ page }) => {
  await page.goto("/docs/");
  await page.getByRole("button", { name: /Search documentation/ }).click();
  await expect(page.locator(".docs-search-filters").getByRole("button")).toHaveText([
    "All docs",
    "Guides",
    "AI assistants",
    "Developers",
    "Examples",
    "API reference",
  ]);
  await page.getByRole("combobox", { name: "Search" }).fill("schedule");
  await page.getByRole("button", { name: "All docs", exact: true }).focus();
  await page.keyboard.press("Tab");
  await expect(page.getByRole("button", { name: "Guides", exact: true })).toBeFocused();
  await page.getByRole("button", { name: "Guides", exact: true }).click();
  await expect(page.getByRole("button", { name: "Guides", exact: true })).toHaveAttribute(
    "aria-pressed",
    "true",
  );
  await expect(page.getByRole("option", { name: /^Docs Guides/ }).first()).toBeVisible();
  await expect(page.getByRole("option", { name: /^Docs Developers/ })).toHaveCount(0);
  await page.getByRole("button", { name: "Developers", exact: true }).click();
  await expect(page.getByRole("option", { name: /^Docs Developers/ }).first()).toBeVisible();
  await expect(page.getByRole("option", { name: /^Docs Guides/ })).toHaveCount(0);
  await page.getByRole("button", { name: "API reference", exact: true }).click();
  await expect(page.getByRole("option", { name: /^Docs API reference/ }).first()).toBeVisible();
  await expect(page.getByRole("option", { name: /^Docs Developers/ })).toHaveCount(0);
  await page.getByRole("combobox", { name: "Search" }).fill("xyzzyq");
  await expect(page.getByText("No results for “xyzzyq”.")).toBeVisible();
  await page.getByRole("dialog").getByRole("link", { name: "Schedule your first post" }).click();
  await expect(page).toHaveURL(/\/docs\/guides\/quickstart$/);
  await expect(page.getByRole("combobox", { name: "Search" })).not.toBeVisible();
});

test("search ranks guides above assistant and API pages", async ({ page }) => {
  await page.goto("/docs/");
  await page.getByRole("button", { name: /Search documentation/ }).click();
  await expect(page.getByRole("option", { name: "Schedule your first post" })).toBeVisible();
  await page.getByRole("combobox", { name: "Search" }).fill("schedule");
  await expect(page.getByRole("option").first()).toContainText("Guides");
  await page.getByRole("button", { name: /Close/i }).click();
  await expect(page.getByRole("combobox", { name: "Search" })).not.toBeVisible();
});

// Every guide in the reader-facing sections renders its heading.
const sectionGuides = [
  ["/mcp", "Connect an AI assistant to PostMovo"],
  ["/mcp/mcp-guide", "PostMovo MCP server"],
  ["/mcp/grok-bot", "Create a Grok Bot for PostMovo"],
  ["/mcp/mcp-guide/media", "Upload media through an assistant"],
  ["/mcp/mcp-guide/use-cases", "Prompts and troubleshooting for assistants"],
  ["/mcp/skills", "Use PostMovo from a terminal agent"],
  ["/mcp/other-ai-tools", "Other AI tools"],
  ["/automate", "PostMovo developer docs and social media API"],
  ["/automate/data-model", "How PostMovo data fits together"],
  ["/automate/queue", "Queues and posting times"],
  ["/automate/pagination", "Pagination"],
  ["/automate/sdk", "TypeScript SDK for social media posting"],
  ["/automate/sdk/posts", "Schedule posts with the TypeScript SDK"],
  ["/automate/sdk/reliability", "SDK jobs, errors and safe retries"],
  ["/automate/api", "Social media API: make your first request"],
  ["/automate/api/publications", "Schedule posts with the API"],
  ["/automate/api/media", "Upload images and videos with the API"],
  ["/automate/api/reliability", "API errors, retries and idempotency"],
  ["/automate/cli", "Social media CLI for PostMovo"],
  ["/automate/cli/publishing", "Schedule social posts from the terminal"],
  ["/automate/cli/scripts-and-ci", "Post to social media from CI"],
  ["/automate/cli/inspect-and-recover", "Check results and retry failed posts"],
  ["/automate/n8n", "n8n social media node for PostMovo"],
  ["/automate/n8n/build-a-workflow", "Schedule social posts from an n8n workflow"],
  ["/automate/n8n/reliability", "n8n retries and failed posts"],
  ["/examples", "Examples"],
  ["/examples/create-image-post", "Create an image post"],
  ["/guides", "Guides"],
] as const;

test("every section guide renders without page errors", async ({ page }) => {
  test.setTimeout(150_000);
  const errors: string[] = [];
  page.on("pageerror", (error) => errors.push(error.message));
  for (const [route, heading] of sectionGuides) {
    await page.goto(`/docs${route}`);
    await expect(page.getByRole("heading", { level: 1, name: heading }), route).toBeVisible();
    await expect(page.locator("#nd-page")).not.toContainText("Page not found");
  }
  expect(errors).toEqual([]);
});

test("section overview and guide links resolve", async ({ page, request }) => {
  test.setTimeout(150_000);
  const checked = new Set<string>();
  const resolve = async (from: string, selector: string) => {
    await page.goto(`/docs${from}`);
    const links = await page
      .locator(selector)
      .evaluateAll((anchors) => anchors.map((anchor) => anchor.getAttribute("href")!));
    for (const href of links) {
      if (checked.has(href)) continue;
      checked.add(href);
      expect((await request.get(href)).ok(), `${from} -> ${href}`).toBe(true);
    }
  };
  for (const [route] of sectionGuides.filter(([route]) => route.startsWith("/automate"))) {
    await resolve(route, 'main a[href^="/docs/automate/"], main a[href^="/docs/api-reference"]');
  }
  await resolve("/examples", '#nd-page a[href^="/docs/examples/"]');
  await resolve("/api-reference", '#nd-page a[href^="/docs/api-reference/"]');
  await page.goto("/docs/mcp");
  for (const href of ["/mcp/chatgpt", "/mcp/codex", "/mcp/mcp-guide", "/automate"]) {
    await expect(page.locator(`main a[href="/docs${href}"]`).first()).toBeVisible();
    expect((await request.get(`/docs${href}`)).ok(), href).toBe(true);
  }
});

test("mobile sidebar closes with Escape and restores its trigger", async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 900 });
  await page.emulateMedia({ reducedMotion: "reduce" });
  await page.goto("/docs/guides/quickstart");
  const trigger = page.locator("#nd-subnav").getByRole("button", {
    name: "Open Sidebar",
    exact: true,
  });
  await trigger.focus();
  await trigger.press("Enter");
  const sidebar = page.locator("#nd-sidebar-mobile");
  await expect(sidebar).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(trigger).toHaveAttribute("aria-expanded", "false");
  await expect(trigger).toBeFocused();
  await trigger.press("Enter");
  await sidebar.getByRole("link").first().focus();
  await page.keyboard.press("Escape");
  await expect(sidebar).not.toBeVisible();
  await expect(trigger).toBeFocused();
});

test("Escape closes mobile contents and returns focus from a section link", async ({ page }) => {
  await page.setViewportSize({ width: 320, height: 844 });
  await page.emulateMedia({ reducedMotion: "reduce" });
  await page.goto("/docs/guides/quickstart");
  const contents = page.locator("[data-toc-popover]");
  const trigger = contents.getByRole("button");
  const panel = contents.locator("[data-toc-popover-content]");
  await trigger.press("Enter");
  await expect(trigger).toHaveAttribute("aria-expanded", "true");
  await page.keyboard.press("Tab");
  await expect(panel.getByRole("link").first()).toBeFocused();
  await page.keyboard.press("Escape");
  await expect(trigger).toHaveAttribute("aria-expanded", "false");
  await expect(panel).toBeHidden();
  await expect(trigger).toBeFocused();
});

// One phone-width sweep across representative pages replaces per-section
// width and scheme matrices.
for (const scheme of ["light", "dark"] as const) {
  test(`reader pages fit 320px in ${scheme}`, async ({ page }) => {
    test.setTimeout(90_000);
    const errors: string[] = [];
    page.on("pageerror", (error) => errors.push(error.message));
    await page.setViewportSize({ width: 320, height: 900 });
    await page.emulateMedia({ colorScheme: scheme, reducedMotion: "reduce" });
    for (const route of [
      "/",
      "/guides/quickstart",
      "/guides/tracked-links",
      "/mcp",
      "/mcp/mcp-guide",
      "/automate/sdk/posts",
      "/automate/api/media",
      "/automate/n8n/build-a-workflow",
      "/examples/create-draft-post",
      "/api-reference",
      "/api-reference/posts/create-publication",
    ]) {
      await page.goto(`/docs${route}`);
      await expect(page.getByRole("heading", { level: 1 }).first()).toBeVisible();
      expect(
        await page.evaluate(() => document.documentElement.scrollWidth),
        route,
      ).toBeLessThanOrEqual(320);
    }
    expect(errors).toEqual([]);
  });
}
