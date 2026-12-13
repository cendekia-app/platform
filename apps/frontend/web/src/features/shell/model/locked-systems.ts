import { type SystemKey, sections, systems } from "./catalogue";
import { isEntitled } from "./entitlements";
import type { NavSystem } from "./navigation";

/**
 * Why a system sits in the rail without opening: the unit has not bought any of its modules, the person's roles
 * open none of its pages, or its pages are not built in this release yet.
 */
export type LockReason = "unbought" | "role" | "soon";

/** A rail entry that stays visible with a lock, so people see the whole platform (Fariz, 9 Dec 2026). */
export type LockedSystem = {
  key: SystemKey;
  reason: LockReason;
  /** The names of the modules the system brings, for the card the lock opens. */
  modules: (() => string)[];
};

const has = (list: readonly Pick<NavSystem, "key">[], key: SystemKey) =>
  list.some((s) => s.key === key);

/**
 * Every catalogue system the person cannot open from the rail, in catalogue order. `listed` is the navigation the
 * person may see (`navigationFor`); `open` is what is left of it once unbuilt pages drop out (`keepRouted`).
 */
export function lockedSystems(
  entitlements: Parameters<typeof isEntitled>[0],
  listed: readonly Pick<NavSystem, "key">[],
  open: readonly Pick<NavSystem, "key">[],
): LockedSystem[] {
  return systems.flatMap((system) => {
    if (has(open, system.key)) return [];
    const own = sections.filter((s) => s.system === system.key);
    const reason: LockReason = has(listed, system.key)
      ? "soon"
      : own.some((s) => isEntitled(entitlements, s))
        ? "role"
        : "unbought";
    return [{ key: system.key, reason, modules: own.map((s) => s.label) }];
  });
}
