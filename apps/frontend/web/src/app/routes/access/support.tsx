import { createFileRoute } from "@tanstack/react-router";

import { SupportAccessPage } from "~/features/access";
import { useCanAct } from "~/features/shell";

function SupportAccessRoute() {
  const canWrite = useCanAct("/access/support", "access.support_grant.create");
  return <SupportAccessPage canWrite={canWrite} />;
}
export const Route = createFileRoute("/access/support")({ component: SupportAccessRoute });
