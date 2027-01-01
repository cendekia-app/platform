import { createFileRoute } from "@tanstack/react-router";

import { CompletenessPage } from "~/features/importer";
import { useCanAct, useReadPermission, useDataReports } from "~/features/shell";
export const Route = createFileRoute("/data-quality/readiness")({ component: ReportRoute });

function ReportRoute() {
  const scope = useDataReports();
  const can = useReadPermission("importer.completeness.read");
  const readImports = useReadPermission("importer.import.read");
  const createImports = useCanAct("/data-quality/import", "importer.import.create");
  return <CompletenessPage {...scope} can={can} canImport={readImports && createImports} />;
}
