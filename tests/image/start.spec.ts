import { expect, type Page, test } from "@playwright/test";
import { createWorkspace, registerUser } from "../app/helpers.ts";

function collectErrors(page: Page) {
  const errors: string[] = [];
  page.on("pageerror", (error) => errors.push(error.stack ?? String(error)));
  return errors;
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
  await page
    .context()
    .addCookies([
      { name: "openpost_session", value: token, url: baseURL, httpOnly: true, sameSite: "Lax" },
    ]);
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
