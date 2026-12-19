import { createFileRoute } from "@tanstack/react-router";

import { FamilyAnnouncementsPage } from "~/features/family";

export const Route = createFileRoute("/family-school/announcements")({
  component: FamilyAnnouncementsPage,
});
