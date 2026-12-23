import { createFileRoute } from "@tanstack/react-router";

import { CustodyPage } from "~/features/custody";
import { useCustodyAccess } from "~/features/shell";
import { useActiveUnit } from "~/hooks";

function CustodyRoute() {
  const [unit] = useActiveUnit();
  const grants = useCustodyAccess();
  return <CustodyPage key={unit} unit={unit} grants={grants} loading={grants.loading} />;
}
export const Route = createFileRoute("/savings/custody")({ component: CustodyRoute });
