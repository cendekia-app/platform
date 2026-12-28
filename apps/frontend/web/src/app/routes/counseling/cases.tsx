import { createFileRoute } from "@tanstack/react-router";

import { CounsellingPage } from "~/features/affairs";
import { useCanWrite, useScopeUnit } from "~/features/shell";

const path = "/counseling/cases";
function CasesRoute() {
  const canWrite = useCanWrite(path, "affairs.counselling.update");
  return <CounsellingPage unit={useScopeUnit()} canWrite={canWrite} />;
}
export const Route = createFileRoute("/counseling/cases")({ component: CasesRoute });
