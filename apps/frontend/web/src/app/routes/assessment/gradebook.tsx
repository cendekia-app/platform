import { createFileRoute, useNavigate } from "@tanstack/react-router";

import { GradebookPage } from "~/features/grading";
import { ObservationsBeside } from "~/features/preschool";
import {
  useCanDecide,
  useCanWrite,
  useIsOffered,
  useReadPermission,
  useScopeUnit,
} from "~/features/shell";

const path = "/assessment/gradebook";
function GradebookRoute() {
  const unit = useScopeUnit();
  const navigate = useNavigate();
  const plans = useCanDecide("/institution/teaching", "academic.teaching.update");
  const offered = useIsOffered("/preschool/development");
  const observes = useReadPermission("preschool.observation.read") && offered;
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
      beside={
        observes
          ? (of, child, semester) => (
              <ObservationsBeside unit={of} child={child} semester={semester} />
            )
          : undefined
      }
      onPlan={
        plans
          ? () => void navigate({ to: "/institution/teaching", search: (kept) => kept })
          : undefined
      }
    />
  );
}
export const Route = createFileRoute("/assessment/gradebook")({ component: GradebookRoute });
