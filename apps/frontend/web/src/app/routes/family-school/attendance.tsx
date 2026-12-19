import { createFileRoute } from "@tanstack/react-router";

import { FamilyAttendancePage } from "~/features/family";

export const Route = createFileRoute("/family-school/attendance")({
  component: FamilyAttendancePage,
});
