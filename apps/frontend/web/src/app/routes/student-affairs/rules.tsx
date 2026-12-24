import { createFileRoute } from "@tanstack/react-router";

import { RulesPage } from "~/features/affairs";
import { useCanWrite, useScopeUnit } from "~/features/shell";

const path = "/student-affairs/rules";
function RulesRoute() {
  const canWrite = useCanWrite(path, "affairs.policy.update");
  return <RulesPage unit={useScopeUnit()} canWrite={canWrite} />;
}
export const Route = createFileRoute("/student-affairs/rules")({ component: RulesRoute });
