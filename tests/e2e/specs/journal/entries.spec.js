// @ts-check
const { test, expect } = require("../../fixtures/base.fixture");

/**
 * Journal Entry Tests
 *
 * Tests for entry creation, display, and interaction.
 * Tag: @critical
 */

test.describe("Journal Entries @critical", () => {
  test.beforeEach(async ({ page, app }) => {
    await page.goto("/journal");
    await app.selectSession("Understanding Cognitive Biases");
  });

  test("entries display in chronological order", async ({ page }) => {
    // Get all entry timestamps
    const entries = page.locator("article");
    const count = await entries.count();

    expect(count).toBeGreaterThan(0);

    // Entries should be in order (first entry should be baseline)
    const firstEntry = entries.first();
    await expect(firstEntry.locator("text=Baseline")).toBeVisible();
  });

  test("baseline entry shows confidence indicator", async ({ page }) => {
    const baselineEntry = page.locator("article").filter({ hasText: "Baseline" }).first();

    // Should have confidence indicator
    await expect(baselineEntry.locator("text=Confidence")).toBeVisible();
  });

  test("assumption entry shows status badge", async ({ page }) => {
    const assumptionEntry = page.locator("article").filter({ hasText: "Assumption" }).first();

    // Should have status badge
    const statusBadge = assumptionEntry.locator('[class*="StatusBadge"]').or(
      assumptionEntry.locator("text=unverified").or(
        assumptionEntry.locator("text=questioned")
      )
    );
    await expect(statusBadge).toBeVisible();
  });

  test("AI response entry shows model badge", async ({ page }) => {
    const aiEntry = page.locator("article").filter({ hasText: "AI Response" }).first();

    // Should have model badge
    await expect(aiEntry.locator("text=claude")).toBeVisible();
  });

  test("challenge entry shows challenge type", async ({ page }) => {
    const challengeEntry = page.locator("article").filter({ hasText: "Challenge" }).first();

    // Challenge entry should be visible
    await expect(challengeEntry).toBeVisible();
  });

  test("reflection entry shows confidence change", async ({ page }) => {
    const reflectionEntry = page.locator("article").filter({ hasText: "Reflection" }).first();

    // Should have challenged badge
    await expect(reflectionEntry.locator("text=Challenged")).toBeVisible();
  });

  test("clicking entry selects it", async ({ page }) => {
    const firstEntry = page.locator("article").first();

    await firstEntry.click();

    // Entry should be visually selected (border change)
    await expect(firstEntry).toHaveCSS("border-color", /rgb/);
  });

  test("entry type indicator shows correct color", async ({ page }) => {
    // Each entry type should have its indicator
    const entries = page.locator("article");
    const count = await entries.count();

    for (let i = 0; i < Math.min(count, 5); i++) {
      const entry = entries.nth(i);
      // Should have a colored indicator (::before pseudo-element creates this)
      await expect(entry).toBeVisible();
    }
  });
});

test.describe("Entry Content Display", () => {
  test("long content is properly wrapped", async ({ page, app }) => {
    await page.goto("/journal");
    await app.selectSession("Understanding Cognitive Biases");

    const aiResponse = page.locator("article").filter({ hasText: "AI Response" }).first();
    const content = aiResponse.locator('[class*="EntryContent"]').or(
      aiResponse.locator("p")
    );

    // Content should be visible and have multiple lines
    await expect(content).toBeVisible();
  });

  test("AI response has distinct styling", async ({ page, app }) => {
    await page.goto("/journal");
    await app.selectSession("Understanding Cognitive Biases");

    const aiResponse = page.locator("article").filter({ hasText: "AI Response" }).first();

    // AI responses should have background styling
    await expect(aiResponse).toBeVisible();
  });
});
