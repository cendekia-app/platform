import { createFileRoute } from "@tanstack/react-router";

import { PapersPage } from "~/features/exams";
import { useCanWrite, useIsReleased, useScopeUnit } from "~/features/shell";

const path = "/cbt/packages";
function PapersRoute() {
  const paper = useCanWrite(path, "exam.paper.update");
  const result = useCanWrite(path, "exam.result.update");
  const accounts = useIsReleased("access.student_accounts");
  const screens = useIsReleased("exam.screen_exams") && accounts;
  return <PapersPage unit={useScopeUnit()} can={{ paper, result, screens }} />;
}
export const Route = createFileRoute("/cbt/packages")({ component: PapersRoute });
