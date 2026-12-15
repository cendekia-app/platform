import { useSyncExternalStore } from "react";

import type { Period } from "../model/period";

let state: Period = { key: "30d", compare: true };
const listeners = new Set<() => void>();

/** Sets the period for every dashboard in the session. */
export function setPeriod(next: Period) {
  state = next;
  for (const l of listeners) l();
}

function subscribe(listener: () => void) {
  listeners.add(listener);
  return () => void listeners.delete(listener);
}

/** One period for every dashboard in the session, so moving between dashboards keeps the range the person chose. */
export const usePeriod = () => useSyncExternalStore(subscribe, () => state);
