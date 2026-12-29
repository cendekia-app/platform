import { createFileRoute } from "@tanstack/react-router";

import { CashClosingPage } from "~/features/cash-closing";
import { useCanAct, useCustodyAccess } from "~/features/shell";

const route = "/savings/closing";

function CashClosingRoute() {
  return (
    <CashClosingPage
      readHandovers={useCustodyAccess().readHandovers}
      canCount={useCanAct(route, "finance.day_close.create")}
      canLock={useCanAct(route, "finance.day_close.lock")}
    />
  );
}

export const Route = createFileRoute("/savings/closing")({ component: CashClosingRoute });
