import { createFileRoute } from "@tanstack/react-router";

import { ClassSavingsPage } from "~/features/class-savings";
import { useCanAct, useReadPermission } from "~/features/shell";

function ClassRoute() {
  return (
    <ClassSavingsPage
      view="history"
      canExport={useCanAct("/class-savings/history", "finance.report.export")}
      canCorrect={useCanAct("/class-savings/history", "finance.correction.create")}
      canReadCorrections={useReadPermission("finance.correction.read")}
    />
  );
}

export const Route = createFileRoute("/class-savings/history")({ component: ClassRoute });
