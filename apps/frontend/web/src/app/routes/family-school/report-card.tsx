import { createFileRoute, useNavigate } from "@tanstack/react-router";

import { FamilyReportCardPage } from "~/features/family";

function FamilyReportCardRoute() {
  const navigate = useNavigate();
  return (
    <FamilyReportCardPage
      onNavigate={(route) => {
        void navigate({ to: route as never });
      }}
    />
  );
}

export const Route = createFileRoute("/family-school/report-card")({
  component: FamilyReportCardRoute,
});
