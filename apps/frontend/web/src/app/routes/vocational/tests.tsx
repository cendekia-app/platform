import { createFileRoute } from "@tanstack/react-router";

import { useCanWrite, useScopeUnit } from "~/features/shell";
import { TestsPage } from "~/features/vocational";

const path = "/vocational/tests";
function TestsRoute() {
  const unit = useScopeUnit();
  const canManage = useCanWrite(path, "vocational.competency.update");
  return <TestsPage unit={unit} canManage={canManage} />;
}
export const Route = createFileRoute("/vocational/tests")({ component: TestsRoute });
