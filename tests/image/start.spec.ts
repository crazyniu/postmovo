import { expect, type Page, test } from "@playwright/test";
import german from "../../apps/web/messages/de.json" with { type: "json" };
import chinese from "../../apps/web/messages/zh.json" with { type: "json" };
import { createWorkspace, registerUser } from "./helpers.ts";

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

// A section with several pages, such as Posts, puts them in the main menu's place.
const menuOf = (page: Page) =>
  page.getByTestId("sidebar-workspace-navigation").or(page.getByTestId("sidebar-section"));

test("a signed-out visitor gets the sign-in page", async ({ page }) => {
  const errors = collectErrors(page);
  await page.goto("/");
  await expect(page).toHaveURL(/\/login$/);
  await expect(page.locator('input[type="email"]')).toBeVisible({ timeout: 30_000 });
  expect(errors).toEqual([]);
});

test("the page about the phone app opens without signing in", async ({ page }) => {
  const errors = collectErrors(page);
  await page.goto("/get-app");
  await expect(page.getByTestId("get-app").getByRole("heading").first()).toBeAttached({
    timeout: 30_000,
  });
  await expect(page).toHaveURL(/\/get-app$/);
  expect(errors).toEqual([]);
});

test("a new account starts on Home and opens the main pages", async ({
  baseURL,
  page,
  request,
}) => {
  test.setTimeout(120_000);
  const errors = collectErrors(page);
  // No workspace: the app makes the first one itself.
  const { token } = await registerUser(request, "image-check@example.com");
  await signIn(page, token, baseURL);
  let files = 0;
  page.on("response", (response) => {
    if (response.url().includes("/_app/immutable/")) files += 1;
  });
  const menu = menuOf(page).or(page.getByRole("navigation", { name: "Settings sections" }));
  for (const path of ["/", "/calendar", "/media", "/settings"]) {
    files = 0;
    await page.goto(path);
    await expect(menu, path).toBeVisible({ timeout: 30_000 });
    await expect(page.getByRole("heading").first(), path).toBeVisible({ timeout: 30_000 });
    console.log(`${path}: ${files} files`);
  }
  // Without a channel there is one thing to do, and it has to be there.
  await page.goto("/");
  await expect(page.getByTestId("home-connect")).toBeVisible({ timeout: 30_000 });
  await page.goto("/calendar");
  await expect(page.getByTestId("first-networks").getByRole("button").first()).toBeVisible({
    timeout: 30_000,
  });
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
    await expect(page.locator("html"), path).toHaveAttribute("lang", "zh-CN");
    await expect(menuOf(page), path).toBeVisible({ timeout: 30_000 });
    await expect(page.getByRole("heading").first(), path).toBeVisible({ timeout: 30_000 });
  }
  expect(errors).toEqual([]);

  const all = scripts.join("\n");
  expect(all).toContain(chinese.common_retry);
  expect(all).not.toContain(german.app_error_title);
});

test.describe("when the first file does not arrive", () => {
  // The service worker would answer from its own copy.
  test.use({ serviceWorkers: "block" });

  test("the page loads once more by itself, then offers to", async ({ page }) => {
    let loads = 0;
    let refused = 1;
    page.on("request", (request) => {
      if (request.isNavigationRequest()) loads += 1;
    });
    await page.route("**/_app/immutable/entry/start.*.js", (route) =>
      loads === refused ? route.abort() : route.continue(),
    );
    const email = page.locator('input[type="email"]');
    await page.goto("/login");
    await expect(email).toBeVisible({ timeout: 30_000 });
    expect(loads).toBe(2);

    refused = 3;
    await page.goto("/login");
    await page.getByRole("button", { name: "Reload" }).click();
    await expect(email).toBeVisible({ timeout: 30_000 });
    expect(loads).toBe(4);
  });

  test("a long first-file timeout still offers a manual reload after one attempt", async ({
    page,
  }) => {
    let loads = 0;
    page.on("request", (request) => {
      if (request.isNavigationRequest()) loads += 1;
    });
    // Simulate the time that elapses during a slow network timeout on each new document.
    await page.addInitScript(() => {
      const key = "startup-fixture-load";
      const load = Number(sessionStorage.getItem(key) ?? 0) + 1;
      sessionStorage.setItem(key, String(load));
      const now = Date.now.bind(Date);
      Date.now = () => now() + load * 61_000;
    });
    await page.route("**/_app/immutable/entry/start.*.js", (route) =>
      [1, 2, 4].includes(loads) ? route.abort() : route.continue(),
    );
    const email = page.locator('input[type="email"]');
    await page.goto("/login");
    const reload = page.getByRole("button", { name: "Reload" });
    await expect(reload).toBeVisible({ timeout: 30_000 });
    await expect(reload).toHaveCount(1);
    expect(loads).toBe(2);

    await reload.click();
    await expect(email).toBeVisible({ timeout: 30_000 });
    expect(loads).toBe(3);

    // A healthy startup ends the failed chain; a new failure after the cooldown can retry.
    await page.goto("/login");
    await expect(email).toBeVisible({ timeout: 30_000 });
    expect(loads).toBe(5);
  });
});
