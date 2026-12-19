import { createFileRoute } from "@tanstack/react-router";

import { CashClosingPage } from "~/features/cash-closing";
import { useCanAct } from "~/features/shell";

const route = "/savings/closing";

function CashClosingRoute() {
  return (
    <CashClosingPage
      canCount={useCanAct(route, "finance.day_close.create")}
      canLock={useCanAct(route, "finance.day_close.lock")}
      canDemoWrite={useCanAct(route, "finance.day_close.create")}
    />
  );
}

export const Route = createFileRoute("/savings/closing")({ component: CashClosingRoute });
