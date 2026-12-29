import { roleLabel } from "../model/role-label";
import { useShell } from "./use-shell";

export function useAccountIdentity() {
  const { workspace, scope, context } = useShell();
  return {
    accountId: workspace?.accountId,
    permissions: context?.access.permissions.map((p) => p.key) ?? [],
    name: workspace?.person ?? "",
    scope: scope?.kind === "unit" ? scope.unit.name : (workspace?.foundation ?? ""),
    roles: (context?.access.roles ?? []).map((key) => ({ key, label: roleLabel([key]) })),
  };
}
