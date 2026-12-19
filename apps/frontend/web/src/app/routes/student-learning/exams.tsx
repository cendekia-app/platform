import { createFileRoute } from "@tanstack/react-router";

import { StudentExamsPage } from "~/features/family";

export const Route = createFileRoute("/student-learning/exams")({
  component: StudentExamsPage,
});
