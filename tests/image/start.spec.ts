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

test("the main pages open after signing in", async ({ page }) => {
  test.setTimeout(120_000);
  const errors = collectErrors(page);
  // The page's own request context keeps the session cookie.
  const { token } = await registerUser(page.request, "image-check@example.com");
  await createWorkspace(page.request, token, "Image check");
  for (const path of ["/", "/calendar", "/media", "/settings"]) {
    await page.goto(path);
    await expect(page.getByRole("navigation").first(), path).toBeVisible({ timeout: 30_000 });
    await expect(page.getByRole("heading").first(), path).toBeVisible({ timeout: 30_000 });
  }
  expect(errors).toEqual([]);
});
