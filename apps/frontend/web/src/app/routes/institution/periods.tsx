import { createFileRoute } from "@tanstack/react-router";

import { PeriodsPage } from "~/features/master-data";
import { useCanAct, useReadPermission } from "~/features/shell";
import { useActiveUnit } from "~/hooks";
const path = "/institution/periods";
function PeriodsRoute() {
  const [unit] = useActiveUnit();
  const can = {
    year: useCanAct(path, "roster.school_year.create"),
    editYear: useCanAct(path, "roster.school_year.update"),
    activate: useCanAct(path, "roster.school_year.activate"),
    readGrades: useReadPermission("roster.grade_level.read"),
    grade: useCanAct(path, "roster.grade_level.create"),
    editGrade: useCanAct(path, "roster.grade_level.update"),
    archive: useCanAct(path, "roster.grade_level.archive"),
  };
  return <PeriodsPage key={JSON.stringify([unit, can])} unit={unit} can={can} />;
}
export const Route = createFileRoute("/institution/periods")({ component: PeriodsRoute });
