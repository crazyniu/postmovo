import { defineConfig, devices } from "@playwright/test";
import { fileURLToPath } from "node:url";

// Tests the composed site in dist/public-site: run `bun run build -- public-site` first.
const repositoryRoot = fileURLToPath(new URL("../..", import.meta.url));
const port = Number(process.env.OPENPOST_MARKETING_E2E_PORT ?? 4322);
const host = "127.0.0.1";
// CI uses the Chrome of its runner; unset, Playwright starts its own Chromium.
const executablePath = process.env.PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH;

export default defineConfig({
  testDir: ".",
  outputDir: `${repositoryRoot}/test-results`,
  fullyParallel: true,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 1 : 0,
  workers: process.env.CI ? 4 : 2,
  reporter: process.env.CI ? "github" : "list",
  use: {
    ...devices["Desktop Chrome"],
    baseURL: `http://${host}:${port}`,
    trace: "retain-on-failure",
    launchOptions: { executablePath },
  },
  webServer: {
    cwd: repositoryRoot,
    // The wrangler that deploys the site: `bun install` in deploy/cloudflare/app provides it.
    command: `deploy/cloudflare/app/node_modules/.bin/wrangler dev --config tests/marketing/site-server.jsonc --ip ${host} --port ${port}`,
    url: `http://${host}:${port}`,
    timeout: 120_000,
  },
});
