import { expect, type Page, test } from "@playwright/test";
import german from "../../apps/web/messages/de.json" with { type: "json" };
import chinese from "../../apps/web/messages/zh.json" with { type: "json" };
import { assignBuiltInTheme, createWorkspace, registerUser } from "../app/helpers.ts";

function collectErrors(page: Page) {
  const errors: string[] = [];
  page.on("pageerror", (error) => errors.push(error.stack ?? String(error)));
  return errors;
}

async function signIn(page: Page, token: string, url: string | undefined) {
  await page
    .context()
    .addCookies([{ name: "openpost_session", value: token, url, httpOnly: true, sameSite: "Lax" }]);
}

test("a signed-out visitor gets the sign-in page", async ({ page }) => {
  const errors = collectErrors(page);
  await page.goto("/");
  await expect(page).toHaveURL(/\/login$/);
  await expect(page.locator('input[type="email"]')).toBeVisible({ timeout: 30_000 });
  expect(errors).toEqual([]);
});

test("the main pages open after signing in", async ({ baseURL, page, request }) => {
  test.setTimeout(120_000);
  const errors = collectErrors(page);
  const { token } = await registerUser(request, "image-check@example.com");
  await createWorkspace(request, token, "Image check");
  await signIn(page, token, baseURL);
  let files = 0;
  page.on("response", (response) => {
    if (response.url().includes("/_app/immutable/")) files += 1;
  });
  const sidebar = page.getByTestId("sidebar-workspace-navigation");
  // Settings puts its own sections in the sidebar.
  const settings = page.getByRole("navigation", { name: "Settings sections" });
  for (const path of ["/", "/calendar", "/media", "/settings"]) {
    files = 0;
    await page.goto(path);
    await expect(sidebar.or(settings), path).toBeVisible({ timeout: 30_000 });
    await expect(page.getByRole("heading").first(), path).toBeVisible({ timeout: 30_000 });
    console.log(`${path}: ${files} files`);
  }
  expect(errors).toEqual([]);
});

// English is part of the app's files and every other language is one file, so both ways are opened.
test("the main pages open in another language and load no third one", async ({
  baseURL,
  page,
  request,
}) => {
  test.setTimeout(120_000);
  const errors = collectErrors(page);
  const scripts: string[] = [];
  page.on("response", async (response) => {
    if (response.url().endsWith(".js")) scripts.push(await response.text().catch(() => ""));
  });
  await page
    .context()
    .addCookies([{ name: "PARAGLIDE_LOCALE", value: "zh", url: baseURL, sameSite: "Lax" }]);
  await page.goto("/login");
  await expect(page.getByLabel(chinese.common_email).first()).toBeVisible({ timeout: 30_000 });
  await expect(page).toHaveTitle(chinese.auth_login_title);

  const { token } = await registerUser(request, "image-chinese@example.com");
  await createWorkspace(request, token, "Image Chinese");
  await signIn(page, token, baseURL);
  for (const path of ["/", "/calendar", "/community", "/insights", "/media"]) {
    await page.goto(path);
    await expect(page.locator("html"), path).toHaveAttribute("lang", "zh");
    await expect(page.getByTestId("sidebar-workspace-navigation"), path).toBeVisible({
      timeout: 30_000,
    });
    await expect(page.getByRole("heading").first(), path).toBeVisible({ timeout: 30_000 });
  }
  expect(errors).toEqual([]);

  const all = scripts.join("\n");
  expect(all).toContain(chinese.common_retry);
  expect(all).not.toContain(german.app_error_title);
});

test("a reload starts in the workspace's own colors", async ({ baseURL, page, request }) => {
  const { token } = await registerUser(request, "image-colors@example.com");
  const workspace = await createWorkspace(request, token, "Image colors");
  await assignBuiltInTheme(request, token, workspace.id, "flat-rose");
  await signIn(page, token, baseURL);

  // Every main color the page had while the sidebar was there.
  await page.addInitScript(() => {
    const seen: string[] = [];
    Object.assign(window, { seenColors: seen });
    const look = () => {
      if (document.querySelector('[data-testid="sidebar-workspace-navigation"]')) {
        const color = getComputedStyle(document.documentElement).getPropertyValue("--primary");
        if (seen.at(-1) !== color) seen.push(color);
      }
      requestAnimationFrame(look);
    };
    look();
  });
  const root = page.locator("html");
  await page.goto("/");
  await expect(root).toHaveAttribute("data-theme-id", "flat-rose", { timeout: 30_000 });
  const own = await root.evaluate((element) =>
    getComputedStyle(element).getPropertyValue("--primary"),
  );
  await expect
    .poll(() => page.evaluate(() => localStorage.getItem("postmovo.last-theme")))
    .not.toBeNull();

  const answered = page.waitForResponse((response) => response.url().includes("/themes/resolved"));
  await page.reload();
  await expect(page.getByTestId("sidebar-workspace-navigation")).toBeVisible({ timeout: 30_000 });
  await answered;
  await expect(root).toHaveAttribute("data-theme-source", "builtin");
  await page.waitForLoadState("networkidle");
  expect(await page.evaluate(() => Reflect.get(window, "seenColors"))).toEqual([own]);
});
