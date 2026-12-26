import { createFileRoute } from "@tanstack/react-router";

import { useCanDecide, useScopeUnit } from "~/features/shell";
import { SubjectsPage } from "~/features/subjects";

const path = "/institution/subjects";
function SubjectsRoute() {
  const unit = useScopeUnit();
  const can = {
    create: useCanDecide(path, "academic.subject.create"),
    update: useCanDecide(path, "academic.subject.update"),
  };
  return <SubjectsPage key={unit} unit={unit} can={can} />;
}
export const Route = createFileRoute("/institution/subjects")({ component: SubjectsRoute });
