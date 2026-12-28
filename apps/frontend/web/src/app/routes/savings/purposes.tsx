import { createFileRoute } from "@tanstack/react-router";

import { PurposesPage } from "~/features/purposes";
import { useCanAct } from "~/features/shell";
import { useActiveUnit } from "~/hooks";

function PurposesRoute() {
  const [unit] = useActiveUnit();
  return (
    <PurposesPage
      key={unit}
      unit={unit ?? null}
      canPropose={useCanAct("/savings/purposes", "finance.purpose.propose")}
    />
  );
}

export const Route = createFileRoute("/savings/purposes")({ component: PurposesRoute });
