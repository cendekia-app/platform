import { createFileRoute } from "@tanstack/react-router";

import { GuardiansPage } from "~/features/people";
import { useGuardianAccess, useScopeUnit } from "~/features/shell";
import { useOpenedRecord } from "~/hooks";

const path = "/people-data/guardians";
function GuardiansRoute() {
  const unit = useScopeUnit();
  const opened = useOpenedRecord();
  const can = useGuardianAccess(path);
  return (
    <GuardiansPage
      key={JSON.stringify([unit, can, opened.key])}
      unit={unit}
      opened={opened.id}
      can={can}
    />
  );
}
export const Route = createFileRoute("/people-data/guardians")({ component: GuardiansRoute });
