import { createFileRoute } from "@tanstack/react-router";

import { HandoversPage } from "~/features/handovers";
import { useCanAct } from "~/features/shell";
import { useActiveUnit } from "~/hooks";

function HandoversRoute() {
  const [unit] = useActiveUnit();
  const canActLive = useCanAct("/savings/handovers", "finance.handover.create");
  const canAct = import.meta.env.VITE_API_MOCK === "true" || canActLive;
  return <HandoversPage key={unit} canAct={canAct} />;
}
export const Route = createFileRoute("/savings/handovers")({ component: HandoversRoute });
