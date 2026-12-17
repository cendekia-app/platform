import { createFileRoute } from "@tanstack/react-router";

import { HandoversPage } from "~/features/handovers";
import { useCanAct } from "~/features/shell";
import { useActiveUnit } from "~/hooks";

function HandoversRoute() {
  const [unit] = useActiveUnit();
  const canAct = useCanAct("/savings/handovers", "finance.handover.create");
  return <HandoversPage key={unit} canAct={canAct} />;
}
export const Route = createFileRoute("/savings/handovers")({ component: HandoversRoute });
