// @ts-check
const { test as baseTest, expect } = require("@playwright/test");

/**
 * AI&I E2E Test Fixtures
 *
 * Provides custom app object with helpers for authentication,
 * navigation, and common test operations.
 */

/**
 * @typedef {Object} AppFixture
 * @property {() => string} uniqueId - Generate unique ID for test isolation
 * @property {(email: string, password: string) => Promise<void>} login - Login helper
 * @property {() => Promise<void>} loginAsSuperUser - Login as demo super user
 * @property {(data: {email: string, password: string, displayName: string}) => Promise<void>} register - Register new user
 * @property {() => Promise<void>} logout - Logout helper
 * @property {(sessionTitle: string) => Promise<void>} selectSession - Select a session by title
 * @property {(type: string, content: string) => Promise<void>} addEntry - Add a new entry
 * @property {() => Promise<{csiScore: number}>} getCSIScore - Get current CSI score
 */

// Counter for unique IDs
let idCounter = 0;

exports.test = baseTest.extend({
  /**
   * App fixture with common helpers
   * @type {AppFixture}
   */
  app: async ({ page }, use) => {
    const app = {
      /**
       * Generate unique ID for test isolation
       */
      uniqueId: (prefix = "test") => {
        idCounter++;
        const timestamp = Date.now();
        return `${prefix}_${timestamp}_${idCounter}`;
      },

      /**
       * Login with email and password
       */
      login: async (email, password) => {
        await page.goto("/login");
        await page.fill('[data-testid="email-input"]', email);
        await page.fill('[data-testid="password-input"]', password);
        await page.click('[data-testid="login-button"]');
        await page.waitForURL("/");
      },

      /**
       * Login as the demo super user
       */
      loginAsSuperUser: async () => {
        await app.login("super.user@ovasabi.studio", "password123");
      },

      /**
       * Register a new user
       */
      register: async ({ email, password, displayName }) => {
        await page.goto("/register");
        await page.fill('[data-testid="email-input"]', email);
        await page.fill('[data-testid="password-input"]', password);
        await page.fill('[data-testid="display-name-input"]', displayName);
        await page.click('[data-testid="register-button"]');
        await page.waitForURL("/");
      },

      /**
       * Logout
       */
      logout: async () => {
        await page.click('[data-testid="user-menu"]');
        await page.click('[data-testid="logout-button"]');
        await page.waitForURL("/login");
      },

      /**
       * Select a session by title
       */
      selectSession: async (sessionTitle) => {
        const sessionCard = page.locator(`text=${sessionTitle}`).first();
        await sessionCard.click();
        await expect(page.locator("h2")).toContainText(sessionTitle);
      },

      /**
       * Add a new entry
       */
      addEntry: async (type, content) => {
        await page.click(`[data-testid="add-entry-button"]`);
        await page.click(`[data-testid="entry-type-${type}"]`);
        await page.fill('[data-testid="entry-content"]', content);
        await page.click('[data-testid="submit-entry"]');
        await expect(page.locator(`text=${content.substring(0, 50)}`)).toBeVisible();
      },

      /**
       * Get current CSI score
       */
      getCSIScore: async () => {
        const scoreText = await page.locator('[data-testid="csi-score"]').textContent();
        return { csiScore: parseFloat(scoreText || "0") };
      },
    };

    await use(app);
  },
});

exports.expect = expect;
