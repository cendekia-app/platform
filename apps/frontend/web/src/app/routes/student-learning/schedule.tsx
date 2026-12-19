import { createFileRoute } from "@tanstack/react-router";

import { FamilySchedulePage } from "~/features/family";

export const Route = createFileRoute("/student-learning/schedule")({
  component: FamilySchedulePage,
});
