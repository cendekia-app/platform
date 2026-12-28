import { useState } from "react";

/**
 * Keeps a page on what it shows while the person has unsaved work there, even when the URL moves on. `moved` says the
 * URL now asks for something else, so the page can ask the person to stay or let the work go.
 */
export function useHeld<T>(target: T, same: (a: T, b: T) => boolean) {
  const [held, setHeld] = useState<T | null>(null);
  return {
    shown: held ?? target,
    held,
    moved: held !== null && !same(held, target),
    hold: (dirty: boolean) => setHeld((now) => (dirty ? (now ?? target) : null)),
    leave: () => setHeld(null),
  };
}
