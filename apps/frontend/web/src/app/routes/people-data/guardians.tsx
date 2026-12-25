import { createFileRoute } from "@tanstack/react-router";

import { GuardiansPage } from "~/features/people";
import { useGuardianAccess, useScopeUnit } from "~/features/shell";

const path = "/people-data/guardians";
function GuardiansRoute() {
  const unit = useScopeUnit();
  const can = useGuardianAccess(path);
  return <GuardiansPage key={JSON.stringify([unit, can])} unit={unit} can={can} />;
}
export const Route = createFileRoute("/people-data/guardians")({ component: GuardiansRoute });
