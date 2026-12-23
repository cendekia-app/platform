import { parseAsString, useQueryState } from "nuqs";

import { findFeature } from "../model/catalogue";
import { moduleState } from "../model/entitlements";
import { canAct, lensesFor } from "../model/lenses";
import { pageLens } from "../model/page-lens";
import { useShell } from "./use-shell";

/**
 * True when the page at `route` may show the write action behind `permission` (a full key, `finance.deposit.create`)
 * in the lens in view (spec 0006 UX-002, spec 0031 FR-007).
 * False until the scope's context loads, so a write action never flashes for a reader.
 */
export function useCanAct(route: string, permission: string): boolean {
  return usePageAccess(route, permission).canAct;
}

export function usePageAccess(route: string, permission: string) {
  const { context } = useShell();
  const [requested] = useQueryState("lens", parseAsString);
  const found = findFeature(route);
  if (!context || !found) return { lens: undefined, canAct: false };
  const { section, feature } = found;
  const lens = pageLens(requested, lensesFor(feature, context.access), context.access);
  if (!lens) return { lens: undefined, canAct: false };
  const state = moduleState(context.entitlements, section);
  return {
    lens,
    state,
    canAct: canAct(permission, lens, {
      access: context.access,
      state,
    }),
  };
}

/**
 * True when the person may decide what waits in the module of `route`. The approvals page asks this instead of
 * `useCanAct`: a principal reads the page a request came from in Pantau, or not at all, and still decides on it.
 */
export function useCanDecide(route: string, permission: string): boolean {
  const { context } = useShell();
  const found = findFeature(route);
  if (!context || !found) return false;
  return canAct(permission, "kelola", {
    access: context.access,
    state: moduleState(context.entitlements, found.section),
  });
}

/** Read access is still available when the workspace disallows writes. */
export function useReadPermission(permission: string) {
  const { context } = useShell();
  return context?.access.permissions.some((item) => item.key === permission) ?? false;
}

/** Resolved scope, including the default unit when the URL omitted it. */
export function useScopeUnit() {
  const { scope } = useShell();
  return scope?.kind === "unit" ? scope.unit.id : null;
}

export function useDataReports() {
  const { workspace, scope, context } = useShell();
  return {
    unit: scope?.kind === "unit" ? scope.unit.id : null,
    units: workspace?.units ?? [],
    foundation:
      scope?.kind === "foundation" && workspace?.acrossUnits ? workspace.foundationId : undefined,
    enabled: context?.flags.some((f) => f.key === "importer.reports" && f.enabled) ?? false,
  };
}
