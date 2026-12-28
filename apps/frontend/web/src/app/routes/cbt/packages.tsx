import { createFileRoute } from "@tanstack/react-router";

import { PapersPage } from "~/features/exams";
import { useCanWrite, useScopeUnit } from "~/features/shell";

const path = "/cbt/packages";
function PapersRoute() {
  const paper = useCanWrite(path, "exam.paper.update");
  const result = useCanWrite(path, "exam.result.update");
  return <PapersPage unit={useScopeUnit()} can={{ paper, result }} />;
}
export const Route = createFileRoute("/cbt/packages")({ component: PapersRoute });
