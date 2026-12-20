import { createFileRoute } from "@tanstack/react-router";

import { HandoversPage } from "~/features/handovers";
import { useCanAct } from "~/features/shell";
import { useActiveUnit } from "~/hooks";

function HandoversRoute() {
  const [unit] = useActiveUnit();
  const canCorrect = useCanAct("/savings/handovers", "finance.handover.correct");
  const canResolve = useCanAct("/savings/handovers", "finance.handover.resolve");
  const canActLive = useCanAct("/savings/handovers", "finance.handover.count");
  const canAct = import.meta.env.VITE_API_MOCK === "true" || canActLive;
  return (
    <HandoversPage
      canCorrect={canCorrect}
      canResolve={canResolve}
      key={unit}
      unit={unit}
      canAct={canAct}
    />
  );
}
export const Route = createFileRoute("/savings/handovers")({ component: HandoversRoute });
