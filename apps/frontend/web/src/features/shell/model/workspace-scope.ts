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
