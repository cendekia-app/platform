import { createFileRoute } from "@tanstack/react-router";

import { StudentGradesPage } from "~/features/family";

export const Route = createFileRoute("/student-learning/grades")({
  component: StudentGradesPage,
});
