import type { Feature, Lens } from "./catalogue";
import type { EntitlementState } from "./entitlements";

/**
 * The built-in roles (spec 0005 FR-001), with the prototype's superadmin: the one role that opens everything the school
 * runs and, at the foundation tier, the foundation's own pages (prototype, 10 Dec 2026).
 */
export type RoleKey =
  | "superadmin"
  | "operator"
  | "treasurer"
  | "teller"
  | "homeroom_teacher"
  | "teacher"
  | "principal"
  | "foundation_board"
  | "guardian"
  | "console_staff";

/** A permission the person holds in the unit, over every record (`all`) or only their own (`own`). */
type HeldPermission = { key: string; relation: "all" | "own" };

/** What `getMyAccess` returns for the person in the current unit (spec 0005 FR-006). */
export type Access = {
  roles: readonly RoleKey[];
  /** A read-only membership never writes, whatever its roles hold (spec 0005 BR-003). */
  readOnly: boolean;
  permissions: readonly HeldPermission[];
};

/** Roles that lead: they oversee by default and switch to Kelola only for what they run themselves. */
const leaders: ReadonlySet<RoleKey> = new Set(["principal", "foundation_board"]);
/** Roles whose `own` relation is their own child, not the class groups or desk they hold. */
const family: ReadonlySet<RoleKey> = new Set(["guardian"]);

const isRead = (permission: string) => /\.(read|list)$/.test(permission);
const resourceOf = (permission: string) => permission.slice(0, permission.lastIndexOf("."));

/**
 * The lenses a person has on a feature, in the feature's order; none means the page is hidden. Unit-wide writing
 * gives Kelola, unit-wide reading Pantau (a leader keeps Pantau beside Kelola), and an `own` relation gives Kelas to
 * staff and Pribadi to a guardian.
 */
export function lensesFor(feature: Feature, access: Access): Lens[] {
  const granted = new Set<Lens>();
  const ownLens: Lens = access.roles.some((r) => family.has(r)) ? "pribadi" : "kelas";
  for (const held of access.permissions) {
    if (resourceOf(held.key) !== feature.permission && !feature.reads?.includes(held.key)) continue;
    if (feature.actions && !isRead(held.key)) continue;
    if (held.relation === "own") granted.add(ownLens);
    else if (isRead(held.key) || access.readOnly) granted.add("pantau");
    else granted.add("kelola");
  }
  addActionLenses(feature, access, ownLens, granted);
  if (granted.has("kelola")) {
    if (access.roles.some((r) => leaders.has(r))) granted.add("pantau");
    else granted.delete("pantau");
  }
  return feature.lenses.filter((lens) => granted.has(lens));
}

function addActionLenses(feature: Feature, access: Access, ownLens: Lens, granted: Set<Lens>) {
  if (feature.actions && granted.size && !access.readOnly) {
    for (const held of access.permissions) {
      if (feature.actions.includes(held.key))
        granted.add(held.relation === "own" ? ownLens : "kelola");
    }
  }
}

/** The lens a page opens in: Pantau for a leader who has it, otherwise the feature's first. */
export function defaultLens(lenses: readonly Lens[], access: Access): Lens | undefined {
  const leads = access.roles.some((r) => leaders.has(r));
  return leads && lenses.includes("pantau") ? "pantau" : lenses[0];
}

/**
 * True when the page may render the write action behind `permission` in `lens`. Pantau never writes (spec 0031
 * FR-007), nor does a lapsed module (spec 0006 UX-002) or a read-only membership; Kelola needs the permission over
 * every record, Kelas and Pribadi accept their own.
 */
export function canAct(
  permission: string,
  lens: Lens,
  context: { access: Access; state: EntitlementState },
): boolean {
  if (lens === "pantau" || context.state !== "active" || context.access.readOnly) return false;
  const held = context.access.permissions.find((p) => p.key === permission);
  if (!held || isRead(permission)) return false;
  return lens !== "kelola" || held.relation === "all";
}
