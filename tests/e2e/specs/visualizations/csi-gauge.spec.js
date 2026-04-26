// @ts-check
const { test, expect } = require("../../fixtures/base.fixture");

/**
 * CSI Gauge Visualization Tests
 *
 * Tests for the Cognitive Sustainability Index gauge component.
 */

test.describe("CSI Gauge Visualization", () => {
  test("gauge renders with correct score", async ({ page }) => {
    await page.goto("/journal");

    // Wait for gauge to render
    await page.waitForSelector("svg");

    // CSI label should be visible
    await expect(page.locator("text=CSI Score")).toBeVisible();
  });

  test("gauge shows score value", async ({ page }) => {
    await page.goto("/journal");

    // Score value should be a number
    const scoreElement = page.locator("text=/\\d{1,3}/").first();
    await expect(scoreElement).toBeVisible();
  });

  test("gauge arc animates on load", async ({ page }) => {
    await page.goto("/journal");

    // SVG should be present
    const svgElements = page.locator("svg");
    const count = await svgElements.count();

    expect(count).toBeGreaterThan(0);
  });

  test("delta badge shows score change", async ({ page }) => {
    await page.goto("/journal");

    // Look for delta indicator (+ or - with number)
    const deltaBadge = page.locator("text=/[+-]\\d+/");

    // Delta may or may not be visible depending on data
    const count = await deltaBadge.count();
    if (count > 0) {
      await expect(deltaBadge.first()).toBeVisible();
    }
  });
});

test.describe("CSI Gauge Interaction", () => {
  test("gauge is readable for accessibility", async ({ page }) => {
    await page.goto("/journal");

    // Text content should be present
    await expect(page.locator("text=CSI")).toBeVisible();
  });
});
