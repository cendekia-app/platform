import { createFileRoute } from "@tanstack/react-router";

import { useCanDecide, useScopeUnit } from "~/features/shell";
import { TeachingPage } from "~/features/subjects";

const path = "/institution/teaching";
function TeachingRoute() {
  const unit = useScopeUnit();
  return (
    <TeachingPage key={unit} unit={unit} canSave={useCanDecide(path, "academic.teaching.update")} />
  );
}
export const Route = createFileRoute("/institution/teaching")({ component: TeachingRoute });
