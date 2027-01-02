import { parseAsString, useQueryState } from "nuqs";

import { findFeature } from "../model/catalogue";
import { moduleState } from "../model/entitlements";
import { type FlagKey, isReleased } from "../model/flags";
import { canAct, lensesFor } from "../model/lenses";
import { pageLens } from "../model/page-lens";
import { routeAccess } from "../model/route-access";
import { useShell } from "./use-shell";

/**
 * True when the page at `route` may show the write action behind `permission` (a full key, `finance.deposit.create`)
 * in the lens in view (spec 0006 UX-002, spec 0031 FR-007).
 * False until the scope's context loads, so a write action never flashes for a reader, and while the page waits for
 * its release: nothing waits on a page the unit does not have.
 */
export function useCanAct(route: string, permission: string): boolean {
  return usePageAccess(route, permission).canAct;
}

export function usePageAccess(route: string, permission: string) {
  const { context } = useShell();
  const [requested] = useQueryState("lens", parseAsString);
  const found = findFeature(route);
  if (!context || !found || !isReleased(context.flags, found.feature.flag))
    return { lens: undefined, canAct: false };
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
 * True when the person may decide what waits in the module of `route`. Pages where requests wait ask this
 * instead of `useCanAct`: a principal reads the page a request came from in Pantau, or not at all, and still decides.
 */
export function useCanDecide(route: string, permission: string): boolean {
  const { context } = useShell();
  const found = findFeature(route);
  if (!context || !found || !isReleased(context.flags, found.feature.flag)) return false;
  return canAct(permission, "kelola", {
    access: context.access,
    state: moduleState(context.entitlements, found.section),
  });
}

/** True when the person may do this for themselves or for everyone, and the module of `route` takes changes. */
export function useCanWrite(route: string, permission: string): boolean {
  const { context } = useShell();
  const found = findFeature(route);
  if (!context || !found || !isReleased(context.flags, found.feature.flag)) return false;
  return canAct(permission, "kelas", {
    access: context.access,
    state: moduleState(context.entitlements, found.section),
  });
}

/** Read access is still available when the workspace disallows writes. */
export function useReadPermission(permission: string) {
  const { context } = useShell();
  return context?.access.permissions.some((item) => item.key === permission) ?? false;
}

/** True when the flow behind a rollout flag is open for the unit. */
export function useIsReleased(flag: FlagKey) {
  const { context } = useShell();
  return !!context && isReleased(context.flags, flag);
}

/** True for a homeroom teacher, whose own class waits for them; others with the same permission only step in. */
export function useLeadsClass() {
  const { context } = useShell();
  return context?.access.roles.includes("homeroom_teacher") ?? false;
}

/** True when the unit runs the flow behind `route`, whoever may open the page itself. */
export function useIsOffered(route: string) {
  const { context } = useShell();
  if (!context) return false;
  const access = routeAccess(route, context);
  return access === "open" || access === "forbidden";
}

/** The foundation the person sits on the board of, whichever school is in view. */
export function useBoardFoundation() {
  return useShell().workspace?.foundationId ?? null;
}

/** The foundation whose units are read together, while no single unit is in view. */
export function useScopeFoundation() {
  const { scope, workspace } = useShell();
  return scope?.kind === "foundation" ? (workspace?.foundationId ?? null) : null;
}

export function usePrincipalUnit() {
  const { scope, context } = useShell();
  return scope?.kind === "unit" && context?.access.roles.includes("principal")
    ? scope.unit.id
    : null;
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
    foundation: workspace?.acrossUnits ? workspace.foundationId : undefined,
    enabled: context?.flags.some((f) => f.key === "importer.reports" && f.enabled) ?? false,
  };
}
