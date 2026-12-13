import { type SystemKey, sections, systems } from "./catalogue";
import { isEntitled } from "./entitlements";
import type { NavSystem } from "./navigation";

/** Why a system sits in the rail without opening: the unit has not bought any of its modules, or the person's roles open none of its pages. */
export type LockReason = "unbought" | "role";

/** A rail entry that stays visible with a lock, so people see the whole platform (Fariz, 9 Dec 2026). */
export type LockedSystem = {
  key: SystemKey;
  reason: LockReason;
  /** The names of the modules the system brings, for the card the lock opens. */
  modules: (() => string)[];
};

/** Family and pupil views follow the school's modules; they are never what a system is sold as. */
const isOwnView = (id: string) => id.startsWith("family-") || id.startsWith("student-");

/**
 * Every catalogue system the person cannot open from the rail, in catalogue order, as the prototype draws it. Akun
 * Cendekia never shows locked, and Yayasan only at the foundation tier (`foundationTier`): a unit's staff never read up
 * into the foundation (permission spec, 9 Dec 2026). The card lists the modules the unit bought, or every module when it
 * bought none.
 */
export function lockedSystems(
  entitlements: Parameters<typeof isEntitled>[0],
  open: readonly Pick<NavSystem, "key">[],
  foundationTier: boolean,
): LockedSystem[] {
  return systems.flatMap((system) => {
    if (system.key === "account" || (system.key === "foundation" && !foundationTier)) return [];
    if (open.some((s) => s.key === system.key)) return [];
    const own = sections.filter((s) => s.system === system.key && !isOwnView(s.id));
    const bought = own.filter((s) => isEntitled(entitlements, s));
    const listed = bought.length > 0 ? bought : own;
    if (listed.length === 0) return [];
    const reason: LockReason = bought.length > 0 ? "role" : "unbought";
    return [{ key: system.key, reason, modules: listed.map((s) => s.label) }];
  });
}
