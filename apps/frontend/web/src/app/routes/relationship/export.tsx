import { createFileRoute } from "@tanstack/react-router";

import { SchoolCopyPage } from "~/features/school-copy";
import { useScopeUnit } from "~/features/shell";

function ExportRoute() {
  const unit = useScopeUnit();
  return <SchoolCopyPage key={unit} unit={unit} />;
}

export const Route = createFileRoute("/relationship/export")({ component: ExportRoute });
