import { defineConfig, devices } from "@playwright/test";

// Opens the built server image, so a bundle that cannot start fails before it is
// deployed. deploy-app.yml starts the container first.
export default defineConfig({
  testDir: ".",
  forbidOnly: !!process.env.CI,
  workers: 1,
  reporter: process.env.CI ? "github" : "list",
  use: {
    ...devices["Desktop Chrome"],
    baseURL: process.env.POSTMOVO_IMAGE_URL ?? "http://localhost:8080",
    launchOptions: { executablePath: process.env.PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH },
  },
});
