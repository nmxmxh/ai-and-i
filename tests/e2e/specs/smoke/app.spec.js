// @ts-check
const { test, expect } = require("../../fixtures/base.fixture");

/**
 * AI&I Smoke Tests
 *
 * Fast confidence checks for core functionality.
 * Tag: @smoke
 */

test.describe("Landing Page Tests @smoke", () => {
  test("landing page loads successfully", async ({ page }) => {
    await page.goto("/");

    // Check logo is visible
    await expect(page.locator("text=AI&I")).toBeVisible();
  });

  test("landing page header renders correctly", async ({ page }) => {
    await page.goto("/");

    // Header should be visible
    await expect(page.locator("header")).toBeVisible();

    // Should have navigation links
    await expect(page.locator("text=WHY")).toBeVisible();
    await expect(page.locator("text=HOW")).toBeVisible();
    await expect(page.locator("text=CWF")).toBeVisible();
  });

  test("CWF demo section is visible", async ({ page }) => {
    await page.goto("/");

    // Should show demo section
    await expect(page.locator("text=LIVE DEMO")).toBeVisible();
    await expect(page.locator("text=CWF CONVERTER")).toBeVisible();
  });

  test("CWF demo converts input", async ({ page }) => {
    await page.goto("/");

    // Find and click convert button
    const convertBtn = page.locator("button:has-text('CONVERT TO CWF')");
    await convertBtn.click();

    // Wait for conversion (with loading state)
    await page.waitForTimeout(500);

    // Check output appears
    await expect(page.locator("text=SESSION|")).toBeVisible();
  });

  test("auth links work", async ({ page }) => {
    await page.goto("/");

    // Check sign in link
    await expect(page.locator("text=SIGN IN")).toBeVisible();
    await expect(page.locator("text=GET STARTED")).toBeVisible();
  });
});

test.describe("Journal App Tests @smoke", () => {
  test("journal page loads with demo data", async ({ page }) => {
    await page.goto("/journal");

    // Header should be visible
    await expect(page.locator("header")).toBeVisible();

    // Should have sessions section
    await expect(page.locator("text=Sessions")).toBeVisible();

    // Should have CSI Score section
    await expect(page.locator("text=CSI Score")).toBeVisible();
  });

  test("demo sessions are visible", async ({ page }) => {
    await page.goto("/journal");

    // Should show demo sessions
    await expect(page.locator("text=Understanding Cognitive Biases")).toBeVisible();
    await expect(page.locator("text=Learning Rust Memory Model")).toBeVisible();
  });

  test("session selection works", async ({ page, app }) => {
    await page.goto("/journal");

    // Click on a session
    await app.selectSession("Understanding Cognitive Biases");

    // Should show session content
    await expect(page.locator("h2")).toContainText("Understanding Cognitive Biases");
  });

  test("entries display with correct types", async ({ page, app }) => {
    await page.goto("/journal");

    // Select session with entries
    await app.selectSession("Understanding Cognitive Biases");

    // Check entry types are displayed
    await expect(page.locator("text=Baseline").first()).toBeVisible();
    await expect(page.locator("text=Assumption").first()).toBeVisible();
  });

  test("CSI gauge displays score", async ({ page }) => {
    await page.goto("/journal");

    // CSI gauge should show a score
    const gauge = page.locator('[data-testid="csi-gauge"]').or(page.locator("text=CSI Score").locator(".."));
    await expect(gauge).toBeVisible();
  });
});
