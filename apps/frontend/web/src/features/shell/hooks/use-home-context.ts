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
 * (and so gets the overview), and the entitlement check its blocks pass through. `home` is null when no usable scope is known.
 */
export function useHomeContext() {
  const { workspace, scope, context, home: groups, loading, failed, retry } = useShell();
  const entitlements = context?.entitlements;
  const isOn = useCallback(
    (ref: { module: string; part?: string }) => !!entitlements && isEntitled(entitlements, ref),
    [entitlements],
  );
  const home = useMemo(() => {
    if (!workspace || !scope || !context) return null;
    return {
      person: workspace.person,
      foundationTier: scope.kind === "foundation",
      approvalsRoute:
        groups.flatMap((group) => group.items).find((item) => item.route === "/approvals")?.route ??
        null,
      canReadLedger:
        scope.kind !== "foundation" &&
        isOn({ module: "finance" }) &&
        context.access.permissions.some((p) => p.key === "finance.reconciliation.read"),
      leads: context.access.roles.some((r) => OVERVIEW_ROLES.has(r)),
      isOn,
    };
  }, [workspace, scope, context, groups, isOn]);
  return { home, loading, failed, retry };
}
