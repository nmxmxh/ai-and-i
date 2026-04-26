/**
 * AI&I Theme Configuration
 *
 * Black and white journal aesthetic with minimal accent colors
 * for assumption status visualization only.
 */

export const theme = {
  // ═══════════════════════════════════════════════════════════════════════════════
  // COLORS
  // ═══════════════════════════════════════════════════════════════════════════════

  colors: {
    // Primary palette (grayscale)
    ink: {
      black: '#0A0A0A',
      deep: '#1A1A1A',
      graphite: '#2A2A2A',
      pencil: '#4A4A4A',
      light: '#8A8A8A',
    },
    paper: {
      white: '#F5F5F5',
      off: '#E8E8E8',
      cream: '#FAFAFA',
    },

    // Assumption status accents (muted, not vibrant)
    status: {
      unverified: '#D4A574',   // Amber - needs testing
      supported: '#7A9E7A',    // Sage green - evidence found
      contradicted: '#B87070', // Dusty red - counter-evidence
      questioned: '#8B8B60',   // Olive - under challenge
    },

    // Semantic colors
    semantic: {
      success: '#7A9E7A',
      warning: '#D4A574',
      error: '#B87070',
      info: '#8B8B60',
    },

    // Backgrounds
    background: {
      primary: '#FAFAFA',
      secondary: '#F5F5F5',
      elevated: '#FFFFFF',
      dark: '#1A1A1A',
    },

    // Borders
    border: {
      light: '#E8E8E8',
      medium: '#D0D0D0',
      dark: '#4A4A4A',
    },
  },

  // ═══════════════════════════════════════════════════════════════════════════════
  // TYPOGRAPHY
  // ═══════════════════════════════════════════════════════════════════════════════

  fonts: {
    // UI and headings
    heading: "'JetBrains Mono', 'IBM Plex Mono', monospace",

    // Body text and UI elements
    body: "'Inter', 'IBM Plex Sans', -apple-system, BlinkMacSystemFont, sans-serif",

    // Journal content (user-written text)
    journal: "'iA Writer Quattro', 'Literata', Georgia, serif",

    // Code and data
    mono: "'JetBrains Mono', 'Fira Code', 'SF Mono', monospace",
  },

  fontSizes: {
    xs: '0.75rem',    // 12px
    sm: '0.875rem',   // 14px
    base: '1rem',     // 16px
    lg: '1.125rem',   // 18px
    xl: '1.25rem',    // 20px
    '2xl': '1.5rem',  // 24px
    '3xl': '1.875rem', // 30px
    '4xl': '2.25rem', // 36px
  },

  fontWeights: {
    normal: 400,
    medium: 500,
    semibold: 600,
    bold: 700,
  },

  lineHeights: {
    tight: 1.25,
    snug: 1.375,
    normal: 1.5,
    relaxed: 1.625,
    loose: 2,
  },

  // ═══════════════════════════════════════════════════════════════════════════════
  // SPACING
  // ═══════════════════════════════════════════════════════════════════════════════

  spacing: {
    0: '0',
    1: '0.25rem',   // 4px
    2: '0.5rem',    // 8px
    3: '0.75rem',   // 12px
    4: '1rem',      // 16px
    5: '1.25rem',   // 20px
    6: '1.5rem',    // 24px
    8: '2rem',      // 32px
    10: '2.5rem',   // 40px
    12: '3rem',     // 48px
    16: '4rem',     // 64px
    20: '5rem',     // 80px
    24: '6rem',     // 96px
  },

  // ═══════════════════════════════════════════════════════════════════════════════
  // BORDERS
  // ═══════════════════════════════════════════════════════════════════════════════

  borderRadius: {
    none: '0',
    sm: '0.125rem',  // 2px
    base: '0.25rem', // 4px
    md: '0.375rem',  // 6px
    lg: '0.5rem',    // 8px
    xl: '0.75rem',   // 12px
    full: '9999px',
  },

  borderWidth: {
    0: '0',
    1: '1px',
    2: '2px',
  },

  // ═══════════════════════════════════════════════════════════════════════════════
  // SHADOWS
  // ═══════════════════════════════════════════════════════════════════════════════

  shadows: {
    none: 'none',
    sm: '0 1px 2px 0 rgba(0, 0, 0, 0.05)',
    base: '0 1px 3px 0 rgba(0, 0, 0, 0.1), 0 1px 2px -1px rgba(0, 0, 0, 0.1)',
    md: '0 4px 6px -1px rgba(0, 0, 0, 0.1), 0 2px 4px -2px rgba(0, 0, 0, 0.1)',
    lg: '0 10px 15px -3px rgba(0, 0, 0, 0.1), 0 4px 6px -4px rgba(0, 0, 0, 0.1)',
    // Journal-specific: subtle paper shadow
    paper: '0 1px 4px rgba(0, 0, 0, 0.08)',
    // Elevated card shadow
    card: '0 2px 8px rgba(0, 0, 0, 0.08), 0 1px 2px rgba(0, 0, 0, 0.04)',
  },

  // ═══════════════════════════════════════════════════════════════════════════════
  // TRANSITIONS
  // ═══════════════════════════════════════════════════════════════════════════════

  transitions: {
    fast: '150ms ease',
    base: '200ms ease',
    slow: '300ms ease',
    // For status changes
    status: '400ms ease-out',
  },

  // ═══════════════════════════════════════════════════════════════════════════════
  // BREAKPOINTS
  // ═══════════════════════════════════════════════════════════════════════════════

  breakpoints: {
    sm: '640px',
    md: '768px',
    lg: '1024px',
    xl: '1280px',
    '2xl': '1536px',
  },

  // ═══════════════════════════════════════════════════════════════════════════════
  // Z-INDEX
  // ═══════════════════════════════════════════════════════════════════════════════

  zIndex: {
    base: 0,
    dropdown: 100,
    sticky: 200,
    fixed: 300,
    modal: 400,
    popover: 500,
    tooltip: 600,
  },
} as const;

// ═══════════════════════════════════════════════════════════════════════════════
// ENTRY TYPE ICONS (SVG paths for 16x16 viewBox)
// ═══════════════════════════════════════════════════════════════════════════════

export const entryTypeIcons = {
  baseline: 'M8 3a5 5 0 100 10A5 5 0 008 3zM8 14H16',  // Circle with line
  hypothesis: 'M8 2l4 6-4 6-4-6z',  // Diamond
  assumption: 'M8 2l6 12H2z',  // Triangle
  ai_prompt: 'M4 8h8m-4-4l4 4-4 4',  // Arrow right
  ai_response: 'M12 8H4m4-4L4 8l4 4',  // Arrow left
  challenge: 'M8 4a4 4 0 100 8 4 4 0 000-8zm0 10v2',  // Question mark
  reflection: 'M8 3a5 5 0 100 10A5 5 0 008 3zm0 0v5',  // Half-filled circle
  revision: 'M8 3a5 5 0 100 10A5 5 0 008 3zM4 8a4 4 0 018 0',  // Circular arrow
  synthesis: 'M8 3a5 5 0 100 10A5 5 0 008 3z',  // Filled circle
} as const;

// ═══════════════════════════════════════════════════════════════════════════════
// STATUS ICONS
// ═══════════════════════════════════════════════════════════════════════════════

export const statusIcons = {
  unverified: 'M8 3a5 5 0 100 10A5 5 0 008 3z',  // Empty circle
  supported: 'M8 3a5 5 0 100 10A5 5 0 008 3zM6 8l2 2 4-4',  // Checkmark
  contradicted: 'M8 3a5 5 0 100 10A5 5 0 008 3zM5 5l6 6M11 5l-6 6',  // X
  questioned: 'M8 3a5 5 0 100 10A5 5 0 008 3zm0 0v5h5',  // Half circle
} as const;

// ═══════════════════════════════════════════════════════════════════════════════
// TYPE EXPORTS
// ═══════════════════════════════════════════════════════════════════════════════

export type Theme = typeof theme;
export type EntryType = keyof typeof entryTypeIcons;
export type AssumptionStatus = keyof typeof statusIcons;

export default theme;
