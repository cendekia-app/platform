import { createFileRoute } from "@tanstack/react-router";

import { MySessionsPage } from "~/features/admission";
import { useCanWrite, useScopeUnit } from "~/features/shell";

function MySessionsRoute() {
  const unit = useScopeUnit();
  const canRecord = useCanWrite("/admissions/my-sessions", "admission.step_result.update");
  return <MySessionsPage key={unit} unit={unit} canRecord={canRecord} />;
}

export const Route = createFileRoute("/admissions/my-sessions")({ component: MySessionsRoute });
