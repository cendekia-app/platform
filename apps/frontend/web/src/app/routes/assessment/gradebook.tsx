import { createFileRoute, useNavigate } from "@tanstack/react-router";

import { GradebookPage } from "~/features/grading";
import { useCanDecide, useCanWrite, useReadPermission, useScopeUnit } from "~/features/shell";

const path = "/assessment/gradebook";
function GradebookRoute() {
  const unit = useScopeUnit();
  const navigate = useNavigate();
  const plans = useCanDecide("/institution/teaching", "academic.teaching.update");
  const can = {
    update: useCanWrite(path, "grading.gradebook.update"),
    submit: useCanWrite(path, "grading.gradebook.submit"),
    back: useCanWrite(path, "grading.gradebook.return"),
  };
  return (
    <GradebookPage
      can={can}
      unit={unit}
      teaches={useReadPermission("grading.gradebook.update")}
      onPlan={
        plans
          ? () => void navigate({ to: "/institution/teaching", search: (kept) => kept })
          : undefined
      }
    />
  );
}
export const Route = createFileRoute("/assessment/gradebook")({ component: GradebookRoute });
