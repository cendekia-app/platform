import { createFileRoute } from "@tanstack/react-router";

import { NotFoundScreen } from "~/components/states/not-found-screen";
import { ImportPage } from "~/features/importer";
import { useDataReports, useReadPermission, useCanAct } from "~/features/shell";
function ImportRoute() {
  const { unit, enabled } = useDataReports();
  const can = useReadPermission("importer.import.read");
  const write = useCanAct("/data-quality/import", "importer.import.create");
  return unit && enabled && can ? (
    <ImportPage key={unit} unit={unit} write={write} />
  ) : (
    <NotFoundScreen />
  );
}
export const Route = createFileRoute("/data-quality/import")({ component: ImportRoute });
