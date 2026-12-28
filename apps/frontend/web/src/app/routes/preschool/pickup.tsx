import { createFileRoute } from "@tanstack/react-router";

import { GatePage } from "~/features/preschool";
import { useCanWrite, useScopeUnit } from "~/features/shell";

const path = "/preschool/pickup";
function PickupRoute() {
  const unit = useScopeUnit();
  const can = {
    record: useCanWrite(path, "preschool.gate_record.create"),
    void: useCanWrite(path, "preschool.gate_record.void"),
    allow: useCanWrite(path, "preschool.collector.create"),
    stop: useCanWrite(path, "preschool.collector.withdraw"),
  };
  return <GatePage unit={unit} can={can} />;
}
export const Route = createFileRoute("/preschool/pickup")({ component: PickupRoute });
