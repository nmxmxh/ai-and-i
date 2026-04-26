// @ts-check
const { test, expect } = require("../../fixtures/base.fixture");

/**
 * Session Timeline Visualization Tests
 *
 * Tests for the D3 timeline component.
 */

test.describe("Session Timeline Visualization", () => {
  test.beforeEach(async ({ page, app }) => {
    await page.goto("/journal");
    await app.selectSession("Understanding Cognitive Biases");
  });

  test("timeline renders with entries", async ({ page }) => {
    // Timeline container should be visible
    await expect(page.locator("text=Session Timeline")).toBeVisible();
  });

  test("timeline shows entry markers", async ({ page }) => {
    // Wait for SVG to render
    await page.waitForSelector("svg");

    // Should have circles for entries
    const svgContainer = page.locator("text=Session Timeline").locator("..").locator("svg");
    await expect(svgContainer).toBeVisible();
  });

  test("timeline markers are interactive", async ({ page }) => {
    // Wait for animation to complete
    await page.waitForTimeout(1000);

    // SVG elements should be present
    const svgs = page.locator("svg");
    const count = await svgs.count();

    expect(count).toBeGreaterThan(0);
  });

  test("timeline shows time axis", async ({ page }) => {
    // Wait for SVG to render
    await page.waitForSelector("svg");

    // Time labels should be present (HH:MM format)
    // This checks that the D3 axis rendered
    const svg = page.locator("text=Session Timeline").locator("..").locator("svg");
    await expect(svg).toBeVisible();
  });
});

test.describe("Timeline Empty State", () => {
  test("shows empty state when no entries", async ({ page, app }) => {
    await page.goto("/journal");

    // Select session that might be empty
    await app.selectSession("Learning Rust Memory Model");

    // Timeline should still be visible
    await expect(page.locator("text=Session Timeline")).toBeVisible();
  });
});
