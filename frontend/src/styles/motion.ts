/**
 * AI&I Animation Timing System
 *
 * Journal-appropriate motion: deliberate, subtle, purposeful.
 * Based on Material Design 3 principles, adapted for cognitive journal UX.
 */

import { Transition, Variants } from "framer-motion";

// ═══════════════════════════════════════════════════════════════════════════════
// TIMING CONSTANTS (milliseconds)
// ═══════════════════════════════════════════════════════════════════════════════

export const TIMING = {
  /** Micro: Button clicks, toggles, status indicators */
  MICRO: 150,
  /** Standard: Card reveals, dropdowns, entry transitions */
  STANDARD: 250,
  /** Page: Full page transitions, session switching */
  PAGE: 350,
  /** Emphasis: CSI score reveals, milestone celebrations */
  EMPHASIS: 500,
  /** Stagger: Delay between staggered children */
  STAGGER: 60,
  /** Stagger fast: For entry lists with many items */
  STAGGER_FAST: 35,
  /** Ink: Text appearing (typewriter effect timing) */
  INK: 30,
} as const;

// ═══════════════════════════════════════════════════════════════════════════════
// EASING CURVES
// ═══════════════════════════════════════════════════════════════════════════════

export const EASING = {
  /** Standard: Most UI transitions */
  standard: [0.4, 0.0, 0.2, 1.0] as const,
  /** Emphasized: Hero elements, CSI gauge */
  emphasized: [0.0, 0.0, 0.2, 1.0] as const,
  /** Decelerate: Elements entering (pen touching paper) */
  decelerate: [0.0, 0.0, 0.0, 1.0] as const,
  /** Accelerate: Elements exiting (lifting pen from paper) */
  accelerate: [0.4, 0.0, 1.0, 1.0] as const,
  /** Ink: Natural writing motion */
  ink: [0.25, 0.1, 0.25, 1.0] as const,
} as const;

// ═══════════════════════════════════════════════════════════════════════════════
// SPRING CONFIG (for interactive elements)
// ═══════════════════════════════════════════════════════════════════════════════

export const SPRING = {
  /** Default: Interactive elements */
  default: { type: "spring" as const, stiffness: 300, damping: 30 },
  /** Gentle: Subtle movements, scrolling */
  gentle: { type: "spring" as const, stiffness: 200, damping: 25 },
  /** Snappy: Quick response for buttons */
  snappy: { type: "spring" as const, stiffness: 400, damping: 25 },
  /** Counter: For rolling number animations */
  counter: { type: "spring" as const, stiffness: 100, damping: 20, mass: 0.8 },
} as const;

// ═══════════════════════════════════════════════════════════════════════════════
// PRE-COMPOSED TRANSITIONS
// ═══════════════════════════════════════════════════════════════════════════════

export const TRANSITIONS: Record<string, Transition> = {
  micro: { duration: TIMING.MICRO / 1000, ease: EASING.standard },
  standard: { duration: TIMING.STANDARD / 1000, ease: EASING.standard },
  page: { duration: TIMING.PAGE / 1000, ease: EASING.emphasized },
  emphasis: { duration: TIMING.EMPHASIS / 1000, ease: EASING.emphasized },
  enter: { duration: TIMING.STANDARD / 1000, ease: EASING.decelerate },
  exit: { duration: TIMING.MICRO / 1000, ease: EASING.accelerate },
  ink: { duration: TIMING.STANDARD / 1000, ease: EASING.ink },
  spring: SPRING.default,
};

// Stagger container transitions
export const STAGGER_TRANSITIONS = {
  container: {
    staggerChildren: TIMING.STAGGER / 1000,
    delayChildren: TIMING.MICRO / 1000,
  },
  fast: {
    staggerChildren: TIMING.STAGGER_FAST / 1000,
  },
} as const;

// ═══════════════════════════════════════════════════════════════════════════════
// ANIMATION VARIANTS
// ═══════════════════════════════════════════════════════════════════════════════

/** Simple fade in/out */
export const FADE_VARIANTS: Variants = {
  initial: { opacity: 0 },
  animate: { opacity: 1, transition: TRANSITIONS.standard },
  exit: { opacity: 0, transition: TRANSITIONS.micro },
};

/** Slide up with fade (entries appearing) */
export const SLIDE_UP_VARIANTS: Variants = {
  initial: { y: 16, opacity: 0 },
  animate: { y: 0, opacity: 1, transition: TRANSITIONS.standard },
  exit: { y: -8, opacity: 0, transition: TRANSITIONS.exit },
};

/** Scale pop with fade (buttons, cards) */
export const POP_VARIANTS: Variants = {
  initial: { scale: 0.96, opacity: 0 },
  animate: { scale: 1, opacity: 1, transition: TRANSITIONS.standard },
  exit: { scale: 0.96, opacity: 0, transition: TRANSITIONS.micro },
};

/** Ink reveal (journal entries appearing) */
export const INK_REVEAL_VARIANTS: Variants = {
  initial: { opacity: 0, y: 8, filter: "blur(2px)" },
  animate: {
    opacity: 1,
    y: 0,
    filter: "blur(0px)",
    transition: { duration: 0.4, ease: EASING.ink },
  },
  exit: {
    opacity: 0,
    filter: "blur(1px)",
    transition: { duration: 0.15 },
  },
};

/** Page transition */
export const PAGE_VARIANTS: Variants = {
  initial: { opacity: 0 },
  animate: { opacity: 1, transition: TRANSITIONS.page },
  exit: { opacity: 0, transition: { duration: 0.15, ease: EASING.accelerate } },
};

/** Stagger container - applies to parent */
export const STAGGER_CONTAINER_VARIANTS: Variants = {
  initial: {},
  animate: { transition: STAGGER_TRANSITIONS.container },
  exit: {},
};

/** Stagger child - used with stagger container */
export const STAGGER_CHILD_VARIANTS: Variants = {
  initial: { opacity: 0, y: 12 },
  animate: { opacity: 1, y: 0, transition: TRANSITIONS.standard },
  exit: { opacity: 0, y: -8, transition: TRANSITIONS.micro },
};

/** CSI gauge reveal */
export const GAUGE_VARIANTS: Variants = {
  initial: { pathLength: 0, opacity: 0 },
  animate: {
    pathLength: 1,
    opacity: 1,
    transition: { duration: 1.2, ease: EASING.emphasized },
  },
};

/** Assumption status change */
export const STATUS_CHANGE_VARIANTS: Variants = {
  initial: { scale: 1 },
  animate: {
    scale: [1, 1.15, 1],
    transition: { duration: 0.4, ease: EASING.standard },
  },
};

// ═══════════════════════════════════════════════════════════════════════════════
// HOVER & TAP STATES
// ═══════════════════════════════════════════════════════════════════════════════

export const INTERACTIVE_STATES = {
  hover: { scale: 1.02, transition: TRANSITIONS.micro },
  tap: { scale: 0.98, transition: { duration: 0.1 } },
} as const;

// ═══════════════════════════════════════════════════════════════════════════════
// REDUCED MOTION
// ═══════════════════════════════════════════════════════════════════════════════

export const REDUCED_MOTION_VARIANTS: Variants = {
  initial: { opacity: 0 },
  animate: { opacity: 1, transition: { duration: 0.01 } },
  exit: { opacity: 0, transition: { duration: 0.01 } },
};

export function getAccessibleVariants(
  variants: Variants,
  prefersReducedMotion: boolean
): Variants {
  return prefersReducedMotion ? REDUCED_MOTION_VARIANTS : variants;
}

// ═══════════════════════════════════════════════════════════════════════════════
// HOOKS
// ═══════════════════════════════════════════════════════════════════════════════

import { useEffect, useState } from "react";

export function usePrefersReducedMotion(): boolean {
  const [prefersReducedMotion, setPrefersReducedMotion] = useState(false);

  useEffect(() => {
    const mediaQuery = window.matchMedia("(prefers-reduced-motion: reduce)");
    setPrefersReducedMotion(mediaQuery.matches);

    const handleChange = (e: MediaQueryListEvent) => {
      setPrefersReducedMotion(e.matches);
    };

    mediaQuery.addEventListener("change", handleChange);
    return () => mediaQuery.removeEventListener("change", handleChange);
  }, []);

  return prefersReducedMotion;
}
