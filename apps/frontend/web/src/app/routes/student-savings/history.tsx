import { createFileRoute } from "@tanstack/react-router";

import { StudentHistoryPage } from "~/features/family";

export const Route = createFileRoute("/student-savings/history")({
  component: StudentHistoryPage,
});
