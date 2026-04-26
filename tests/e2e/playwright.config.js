// @ts-check
const { defineConfig, devices } = require("@playwright/test");

/**
 * AI&I E2E Test Configuration
 *
 * Following fintech_v1 patterns for comprehensive browser testing.
 */
module.exports = defineConfig({
  testDir: "./specs",
  fullyParallel: true,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 2 : 1,
  workers: process.env.CI ? 3 : 2,
  reporter: [
    ["html", { outputFolder: "playwright-report" }],
    ["list"],
  ],
  timeout: 60000,
  expect: {
    timeout: 10000,
  },
  use: {
    baseURL: process.env.BASE_URL || "http://localhost:5173",
    trace: "on-first-retry",
    screenshot: "only-on-failure",
    video: "retain-on-failure",
  },

  projects: [
    {
      name: "chromium",
      use: { ...devices["Desktop Chrome"] },
    },
    {
      name: "webkit",
      use: { ...devices["Desktop Safari"] },
    },
    // Firefox optional - enable in CI if needed
    // {
    //   name: "firefox",
    //   use: { ...devices["Desktop Firefox"] },
    // },
  ],

  webServer: {
    command: "cd ../.. && cd frontend && npm run build && npm run preview -- --port 5173",
    port: 5173,
    reuseExistingServer: !process.env.CI,
    timeout: 120000,
  },
});
