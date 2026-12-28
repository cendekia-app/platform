/**
 * The entitlement keys the catalogue uses (spec 0006 BR-001): `core` for the foundation-kind modules, the manifest
 * name for every daily and pack module. Platform modules have no key and are always on.
 */
type ModuleKey =
  | "core"
  | "academic"
  | "accounting"
  | "administration"
  | "admission"
  | "affairs"
  | "attendance"
  | "boarding"
  | "canteen"
  | "communication"
  | "consolidation"
  | "coop"
  | "course"
  | "events"
  | "exam"
  | "finance"
  | "grading"
  | "hr"
  | "inclusive"
  | "learning"
  | "library"
  | "meals"
  | "payroll"
  | "preschool"
  | "procurement"
  | "quality"
  | "security"
  | "tahfizh"
  | "transport"
  | "vocational";

/** A module's state for the unit on the school day (spec 0006 FR-008). */
export type EntitlementState = "active" | "read_only" | "not_active";

/**
 * One row of `listUnitEntitlements` (spec 0006 FR-012). `parts` lists the parts sold on their own inside the module
 * (finance: `savings`, `fees`) that the unit pays for; without it every part counts as bought.
 */
export type UnitEntitlement = {
  module: string;
  state: EntitlementState;
  parts?: readonly string[];
};

/**
 * What a catalogue entry, a dashboard block or a cross-module link depends on: a module (null for the always-on
 * platform) and optionally one part of it.
 */
export type ModuleRef = { module: ModuleKey | null; part?: string };

/** A module and part to look up, as a caller outside the catalogue names them; an unknown key is never entitled. */
type ModuleLookup = { module: string | null; part?: string };

/**
 * The state of what `ref` depends on. A module the unit has no row for, or a part it did not buy, is `not_active`, so
 * anything unknown stays hidden.
 */
export function moduleState(
  entitlements: readonly UnitEntitlement[],
  ref: ModuleLookup,
): EntitlementState {
  if (ref.module === null) return "active";
  const row = entitlements.find((e) => e.module === ref.module);
  if (!row) return "not_active";
  if (ref.part !== undefined && row.parts && !row.parts.includes(ref.part)) return "not_active";
  return row.state;
}

/** True when what `ref` depends on may appear: active, or lapsed to read-only (spec 0006 UX-001). */
export function isEntitled(entitlements: readonly UnitEntitlement[], ref: ModuleLookup): boolean {
  return moduleState(entitlements, ref) !== "not_active";
}

/**
 * The items whose module the unit may use, in their order. Dashboards and cross-module links pass their blocks and
 * links through this, so a module that is off drops out everywhere at once (spec 0031 FR-005).
 */
export function keepEntitled<T extends ModuleRef>(
  items: readonly T[],
  entitlements: readonly UnitEntitlement[],
): T[] {
  return items.filter((item) => isEntitled(entitlements, item));
}
