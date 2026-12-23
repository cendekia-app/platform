import { useCanAct } from "./use-can-act";
import { useShell } from "./use-shell";

/** The desk spans several permission resources, including actions on the caller's own cash. */
export function useCustodyAccess() {
  const { context, loading, switchRouteState } = useShell();
  const has = (key: string) => context?.access.permissions.some((p) => p.key === key) ?? false;
  const route = "/savings/custody";
  return {
    loading: loading || switchRouteState === "loading" || !context,
    readHandovers: has("finance.handover.read"),
    readClassReceipts:
      context?.access.permissions.some(
        (p) => p.key === "finance.receipt.read" && p.relation === "own",
      ) ?? false,
    read: has("finance.custody.read"),
    tasks: has("finance.task.read"),
    history: has("finance.cash_transfer.read"),
    staffBalances:
      !!context &&
      (context.access.roles.includes("principal") ||
        context.access.permissions.some(
          (p) => p.key === "finance.custody.read" && p.relation === "own",
        )),
    bank: useCanAct(route, "finance.bank_account.create"),
    transfer: useCanAct(route, "finance.cash_transfer.create"),
    settle: useCanAct(route, "finance.shortage.settle"),
    handover: useCanAct(route, "finance.handover.create"),
  };
}
