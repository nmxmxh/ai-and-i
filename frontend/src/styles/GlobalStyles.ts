/**
 * Global Styles - AI&I
 *
 * CSS reset and global styles with journal aesthetic.
 */

import { createGlobalStyle } from "styled-components";

import { theme } from "./theme";

export const GlobalStyles = createGlobalStyle`
  /* ═══════════════════════════════════════════════════════════════════════════════
   * CSS RESET
   * ═══════════════════════════════════════════════════════════════════════════════ */

  *, *::before, *::after {
    box-sizing: border-box;
  }

  * {
    margin: 0;
    padding: 0;
  }

  html {
    font-size: 16px;
    -webkit-font-smoothing: antialiased;
    -moz-osx-font-smoothing: grayscale;
    text-rendering: optimizeLegibility;
  }

  body {
    font-family: ${theme.fonts.body};
    font-size: ${theme.fontSizes.base};
    line-height: ${theme.lineHeights.normal};
    color: ${theme.colors.ink.deep};
    background-color: ${theme.colors.background.primary};
    min-height: 100vh;
  }

  img, picture, video, canvas, svg {
    display: block;
    max-width: 100%;
  }

  input, button, textarea, select {
    font: inherit;
    color: inherit;
  }

  button {
    cursor: pointer;
    background: none;
    border: none;
  }

  a {
    color: inherit;
    text-decoration: none;
  }

  p, h1, h2, h3, h4, h5, h6 {
    overflow-wrap: break-word;
  }

  #root {
    isolation: isolate;
    min-height: 100vh;
  }

  /* ═══════════════════════════════════════════════════════════════════════════════
   * TYPOGRAPHY
   * ═══════════════════════════════════════════════════════════════════════════════ */

  h1, h2, h3, h4, h5, h6 {
    font-family: ${theme.fonts.heading};
    font-weight: ${theme.fontWeights.semibold};
    line-height: ${theme.lineHeights.tight};
    color: ${theme.colors.ink.black};
  }

  h1 {
    font-size: ${theme.fontSizes["3xl"]};
    letter-spacing: -0.02em;
  }

  h2 {
    font-size: ${theme.fontSizes["2xl"]};
  }

  h3 {
    font-size: ${theme.fontSizes.xl};
  }

  h4 {
    font-size: ${theme.fontSizes.lg};
  }

  code, pre {
    font-family: ${theme.fonts.mono};
  }

  /* ═══════════════════════════════════════════════════════════════════════════════
   * SCROLLBAR
   * ═══════════════════════════════════════════════════════════════════════════════ */

  ::-webkit-scrollbar {
    width: 8px;
    height: 8px;
  }

  ::-webkit-scrollbar-track {
    background: ${theme.colors.background.secondary};
  }

  ::-webkit-scrollbar-thumb {
    background: ${theme.colors.border.medium};
    border-radius: 4px;
  }

  ::-webkit-scrollbar-thumb:hover {
    background: ${theme.colors.ink.light};
  }

  /* ═══════════════════════════════════════════════════════════════════════════════
   * SELECTION
   * ═══════════════════════════════════════════════════════════════════════════════ */

  ::selection {
    background: ${theme.colors.ink.deep};
    color: ${theme.colors.paper.white};
  }

  /* ═══════════════════════════════════════════════════════════════════════════════
   * FOCUS STYLES
   * ═══════════════════════════════════════════════════════════════════════════════ */

  :focus-visible {
    outline: 2px solid ${theme.colors.ink.graphite};
    outline-offset: 2px;
  }

  /* ═══════════════════════════════════════════════════════════════════════════════
   * REDUCED MOTION
   * ═══════════════════════════════════════════════════════════════════════════════ */

  @media (prefers-reduced-motion: reduce) {
    *, *::before, *::after {
      animation-duration: 0.01ms !important;
      animation-iteration-count: 1 !important;
      transition-duration: 0.01ms !important;
      scroll-behavior: auto !important;
    }
  }
`;

export default GlobalStyles;
