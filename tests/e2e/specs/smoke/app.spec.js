// @ts-check
const { test, expect } = require("../../fixtures/base.fixture");

/**
 * AI&I Smoke Tests
 *
 * Fast confidence checks for core functionality.
 * Tag: @smoke
 */

test.describe("App Smoke Tests @smoke", () => {
  test("homepage loads successfully", async ({ page }) => {
    await page.goto("/");

    // Check logo is visible
    await expect(page.locator("text=AI&I")).toBeVisible();
  });

  test("main layout renders correctly", async ({ page }) => {
    await page.goto("/");

    // Header should be visible
    await expect(page.locator("header")).toBeVisible();

    // Should have sessions section
    await expect(page.locator("text=Sessions")).toBeVisible();

    // Should have CSI Score section
    await expect(page.locator("text=CSI Score")).toBeVisible();
  });

  test("demo data loads on initial visit", async ({ page }) => {
    await page.goto("/");

    // Should show demo sessions
    await expect(page.locator("text=Understanding Cognitive Biases")).toBeVisible();
    await expect(page.locator("text=Learning Rust Memory Model")).toBeVisible();
  });

  test("session selection works", async ({ page, app }) => {
    await page.goto("/");

    // Click on a session
    await app.selectSession("Understanding Cognitive Biases");

    // Should show session content
    await expect(page.locator("h2")).toContainText("Understanding Cognitive Biases");
  });

  test("entries display with correct types", async ({ page, app }) => {
    await page.goto("/");

    // Select session with entries
    await app.selectSession("Understanding Cognitive Biases");

    // Check entry types are displayed
    await expect(page.locator("text=Baseline").first()).toBeVisible();
    await expect(page.locator("text=Assumption").first()).toBeVisible();
  });

  test("CSI gauge displays score", async ({ page }) => {
    await page.goto("/");

    // CSI gauge should show a score
    const gauge = page.locator('[data-testid="csi-gauge"]').or(page.locator("text=CSI Score").locator(".."));
    await expect(gauge).toBeVisible();
  });

  test("timeline visualization renders", async ({ page, app }) => {
    await page.goto("/");

    // Select session with entries
    await app.selectSession("Understanding Cognitive Biases");

    // Timeline should be visible
    await expect(page.locator("text=Session Timeline")).toBeVisible();
  });
});
