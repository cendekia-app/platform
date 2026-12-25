import { createFileRoute } from "@tanstack/react-router";

import { useCanWrite, useScopeUnit } from "~/features/shell";
import { PartnersPage } from "~/features/vocational";

const path = "/vocational/partners";
function PartnersRoute() {
  const unit = useScopeUnit();
  const canManage = useCanWrite(path, "vocational.partner.update");
  return <PartnersPage unit={unit} canManage={canManage} />;
}
export const Route = createFileRoute("/vocational/partners")({ component: PartnersRoute });
