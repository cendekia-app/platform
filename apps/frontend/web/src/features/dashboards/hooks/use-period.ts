import { useSyncExternalStore } from "react";

import type { Period } from "../model/period";

let state: Period = { key: "30d", compare: true };
const listeners = new Set<() => void>();

/** Sets the school attendance trend range for this session. */
export function setPeriod(next: Period) {
  state = next;
  for (const l of listeners) l();
}

function subscribe(listener: () => void) {
  listeners.add(listener);
  return () => void listeners.delete(listener);
}

/** School-to-school navigation keeps the chosen attendance range; foundation reads do not subscribe. */
export const usePeriod = () => useSyncExternalStore(subscribe, () => state);
