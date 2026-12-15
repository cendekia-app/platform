import type { FeatureBundle } from "motion/react";

let ready = false;

/**
 * The animation engine, loaded after the first paint. Until it arrives, and for good if it fails to load, motion
 * elements render in their end state, so a page asks `motionReady()` before it starts hidden.
 */
export function loadMotion(): Promise<FeatureBundle> {
  return import("./motion-engine").then((m) => {
    ready = true;
    return m.default;
  });
}

export const motionReady = () => ready;
