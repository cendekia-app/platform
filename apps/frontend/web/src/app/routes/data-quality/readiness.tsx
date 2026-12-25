import { createFileRoute } from "@tanstack/react-router";

import { CompletenessPage } from "~/features/importer";
import { useReadPermission, useDataReports } from "~/features/shell";
export const Route = createFileRoute("/data-quality/readiness")({ component: ReportRoute });

function ReportRoute() {
  const scope = useDataReports();
  const can = useReadPermission("importer.completeness.read");
  return <CompletenessPage {...scope} can={can} />;
}
