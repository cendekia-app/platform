import { createFileRoute } from "@tanstack/react-router";

import { ExportsPage } from "~/features/importer";
import { useReadPermission, useDataReports } from "~/features/shell";
export const Route = createFileRoute("/data-quality/exports")({ component: ReportRoute });

function ReportRoute() {
  const scope = useDataReports();
  const can = useReadPermission("importer.export.read");
  return <ExportsPage {...scope} can={can} />;
}
