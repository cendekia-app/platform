import { createFileRoute } from "@tanstack/react-router";

import { ConductPage } from "~/features/affairs";
import { useCanWrite, useScopeUnit } from "~/features/shell";

const path = "/student-affairs/conduct";
function ConductRoute() {
  const canWrite = useCanWrite(path, "affairs.incident.create");
  return <ConductPage unit={useScopeUnit()} canWrite={canWrite} />;
}
export const Route = createFileRoute("/student-affairs/conduct")({ component: ConductRoute });
