import { createFileRoute } from "@tanstack/react-router";

import { ClubsPage } from "~/features/affairs";
import { useCanWrite, useScopeUnit } from "~/features/shell";

const path = "/student-affairs/extracurricular";
function ExtracurricularRoute() {
  const canWrite = useCanWrite(path, "affairs.club.update");
  return <ClubsPage unit={useScopeUnit()} canWrite={canWrite} />;
}
export const Route = createFileRoute("/student-affairs/extracurricular")({
  component: ExtracurricularRoute,
});
