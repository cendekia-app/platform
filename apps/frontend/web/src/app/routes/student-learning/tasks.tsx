import { createFileRoute } from "@tanstack/react-router";

import { StudentTasksPage } from "~/features/family";

export const Route = createFileRoute("/student-learning/tasks")({
  component: StudentTasksPage,
});
