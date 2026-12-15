import type { Transition, Variants } from "motion/react";

export const EASE = [0.22, 1, 0.36, 1] as const;
export const EASE_IN_OUT = [0.76, 0, 0.24, 1] as const;

/** Seconds, mirroring the --duration-* tokens in globals.css so CSS and motion/react move at the same pace. */
export const DURATION = { instant: 0.1, fast: 0.15, base: 0.24, slow: 0.32, slower: 0.4 } as const;

export const spring: Transition = { type: "spring", stiffness: 520, damping: 40, mass: 0.9 };
export const softSpring: Transition = { type: "spring", stiffness: 260, damping: 30 };

/** Page and section entrance: 6px rise, 240ms, children staggered by 40ms. */
export const stagger: Variants = {
  hidden: {},
  show: { transition: { staggerChildren: 0.04, delayChildren: 0.02 } },
};
export const rise: Variants = {
  hidden: { opacity: 0, y: 6 },
  show: { opacity: 1, y: 0, transition: { duration: 0.32, ease: EASE } },
};
