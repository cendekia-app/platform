import type { Workspace, WorkspaceUnit } from "./shell-repository";

/** What the pages act on: the foundation overview (yayasan) or one unit (lembaga). */
export type Scope = { kind: "foundation" } | { kind: "unit"; unit: WorkspaceUnit };

/**
 * The scope for the unit in the URL. A unit the person may open is kept; anything else falls back to the foundation
 * overview for someone who acts across units, otherwise to their first unit, so a shared link never opens a unit the
 * person may not see. Null when the person may open nothing.
 */
export function scopeOf(workspace: Workspace, unitId: string | null): Scope | null {
  const unit = workspace.units.find((u) => u.id === unitId);
  if (unit) return { kind: "unit", unit };
  if (workspace.acrossUnits && workspace.foundation !== null) return { kind: "foundation" };
  const first = workspace.units[0];
  return first ? { kind: "unit", unit: first } : null;
}

/** The unit the API calls of `scope` send (X-Unit-ID): none for the foundation overview. */
export function unitOf(scope: Scope): string | null {
  return scope.kind === "unit" ? scope.unit.id : null;
}

/**
 * The foundation's name as people say it in the header: without the "Yayasan" or "Yayasan Pendidikan" prefix, so
 * "Yayasan Pendidikan Bina Bangsa" reads "Bina Bangsa". A name that is only the prefix is kept whole.
 */
export function foundationShort(name: string): string {
  const short = name.replace(/^yayasan(\s+pendidikan)?(\s+|$)/i, "").trim();
  return short || name;
}

/** The adapter supplies a display label. Keep an existing level prefix rather than showing it twice. */
export function currentUnitLabel({ name, level }: Pick<WorkspaceUnit, "name" | "level">) {
  const label = level?.trim();
  if (!label) return name;
  const prefix = label.toLowerCase();
  const lowerName = name.trimStart().toLowerCase();
  const rest = lowerName.slice(prefix.length);
  if (lowerName.startsWith(prefix) && (!rest || /^[\s\p{P}]/u.test(rest))) return name;
  return `${label} ${name}`;
}
