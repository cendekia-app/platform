import { createFileRoute } from "@tanstack/react-router";

import { AidPage } from "~/features/affairs";
import { useCanWrite, useScopeUnit } from "~/features/shell";

const path = "/student-affairs/aid";
function AidRoute() {
  const canWrite = useCanWrite(path, "affairs.aid.update");
  return <AidPage unit={useScopeUnit()} canWrite={canWrite} />;
}
export const Route = createFileRoute("/student-affairs/aid")({
  component: AidRoute,
});
