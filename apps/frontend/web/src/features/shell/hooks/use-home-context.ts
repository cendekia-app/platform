import { useCallback, useMemo } from "react";

import { isEntitled } from "../model/entitlements";
import type { RoleKey } from "../model/lenses";
import { useShell } from "./use-shell";

/** Roles whose Ringkasan is the whole-school overview; others keep the welcome until their dashboards are built. */
const OVERVIEW_ROLES: ReadonlySet<RoleKey> = new Set([
  "principal",
  "foundation_board",
  "superadmin",
]);

/**
 * What Beranda needs from the shell: whose page it is, whether it shows the foundation tier, whether the person leads
 * (and so gets the overview), the listed approvals destination, and the entitlement check its blocks pass through.
 * Null until the scope loads.
 */
export function useHomeContext() {
  const { workspace, scope, context, home } = useShell();
  const entitlements = context?.entitlements;
  const isOn = useCallback(
    (ref: { module: string; part?: string }) => !!entitlements && isEntitled(entitlements, ref),
    [entitlements],
  );
  return useMemo(() => {
    if (!workspace || !scope || !context) return null;
    return {
      person: workspace.person,
      foundationTier: scope.kind === "foundation",
      leads: context.access.roles.some((r) => OVERVIEW_ROLES.has(r)),
      approvalsRoute:
        home.flatMap((group) => group.items).find((item) => item.route === "/approvals")?.route ??
        null,
      isOn,
    };
  }, [workspace, scope, context, home, isOn]);
}
