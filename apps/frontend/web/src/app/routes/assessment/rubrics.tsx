import { createFileRoute } from "@tanstack/react-router";

import { RubricsPage } from "~/features/grading";
import { useCanWrite, useScopeUnit } from "~/features/shell";

const path = "/assessment/rubrics";
function RubricsRoute() {
  return (
    <RubricsPage unit={useScopeUnit()} canWrite={useCanWrite(path, "grading.gradebook.update")} />
  );
}
export const Route = createFileRoute("/assessment/rubrics")({ component: RubricsRoute });
