import { createFileRoute } from "@tanstack/react-router";

import { TransfersPage } from "~/features/people";
import { useCanAct, useReadPermission, useScopeUnit } from "~/features/shell";

const path = "/data-quality/transfers";
function TransfersRoute() {
  const unit = useScopeUnit();
  const can = {
    read: useReadPermission("people.transfer.read"),
    accept: useCanAct(path, "people.transfer.accept"),
    decline: useCanAct(path, "people.transfer.decline"),
  };
  return <TransfersPage key={JSON.stringify([unit, can])} unit={unit} can={can} />;
}
export const Route = createFileRoute("/data-quality/transfers")({ component: TransfersRoute });
