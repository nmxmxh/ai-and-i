import { describe, it, expect } from "vitest";

import { theme, entryTypeIcons, statusIcons } from "./theme";

describe("theme", () => {
  describe("colors", () => {
    it("has ink colors", () => {
      expect(theme.colors.ink.black).toBe("#0A0A0A");
      expect(theme.colors.ink.deep).toBe("#1A1A1A");
      expect(theme.colors.ink.graphite).toBe("#2A2A2A");
    });

    it("has paper colors", () => {
      expect(theme.colors.paper.white).toBe("#F5F5F5");
      expect(theme.colors.paper.cream).toBe("#FAFAFA");
    });

    it("has status colors for assumptions", () => {
      expect(theme.colors.status.unverified).toBeDefined();
      expect(theme.colors.status.supported).toBeDefined();
      expect(theme.colors.status.contradicted).toBeDefined();
      expect(theme.colors.status.questioned).toBeDefined();
    });
  });

  describe("typography", () => {
    it("has font families", () => {
      expect(theme.fonts.heading).toContain("JetBrains Mono");
      expect(theme.fonts.body).toContain("Inter");
      expect(theme.fonts.journal).toContain("iA Writer Quattro");
      expect(theme.fonts.mono).toContain("JetBrains Mono");
    });

    it("has font sizes", () => {
      expect(theme.fontSizes.xs).toBe("0.75rem");
      expect(theme.fontSizes.base).toBe("1rem");
      expect(theme.fontSizes["2xl"]).toBe("1.5rem");
    });
  });

  describe("spacing", () => {
    it("has spacing scale", () => {
      expect(theme.spacing[0]).toBe("0");
      expect(theme.spacing[4]).toBe("1rem");
      expect(theme.spacing[8]).toBe("2rem");
    });
  });

  describe("shadows", () => {
    it("has shadow definitions", () => {
      expect(theme.shadows.none).toBe("none");
      expect(theme.shadows.paper).toBeDefined();
      expect(theme.shadows.card).toBeDefined();
    });
  });

  describe("breakpoints", () => {
    it("has responsive breakpoints", () => {
      expect(theme.breakpoints.sm).toBe("640px");
      expect(theme.breakpoints.md).toBe("768px");
      expect(theme.breakpoints.lg).toBe("1024px");
    });
  });
});

describe("entryTypeIcons", () => {
  it("has icons for all entry types", () => {
    expect(entryTypeIcons.baseline).toBeDefined();
    expect(entryTypeIcons.hypothesis).toBeDefined();
    expect(entryTypeIcons.assumption).toBeDefined();
    expect(entryTypeIcons.ai_prompt).toBeDefined();
    expect(entryTypeIcons.ai_response).toBeDefined();
    expect(entryTypeIcons.challenge).toBeDefined();
    expect(entryTypeIcons.reflection).toBeDefined();
    expect(entryTypeIcons.revision).toBeDefined();
    expect(entryTypeIcons.synthesis).toBeDefined();
  });
});

describe("statusIcons", () => {
  it("has icons for all assumption statuses", () => {
    expect(statusIcons.unverified).toBeDefined();
    expect(statusIcons.supported).toBeDefined();
    expect(statusIcons.contradicted).toBeDefined();
    expect(statusIcons.questioned).toBeDefined();
  });
});
