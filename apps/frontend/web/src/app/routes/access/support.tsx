import { createFileRoute } from "@tanstack/react-router";

import { SupportAccessPage } from "~/features/access";
import { useCanAct } from "~/features/shell";

function SupportAccessRoute() {
  const live = useCanAct("/access/support", "access.support_grant.create");
  const canWrite = import.meta.env.VITE_API_MOCK === "true" || live;
  return <SupportAccessPage canWrite={canWrite} />;
}
export const Route = createFileRoute("/access/support")({ component: SupportAccessRoute });
