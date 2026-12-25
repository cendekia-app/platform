import { createFileRoute } from "@tanstack/react-router";

import { CentralPage } from "~/features/admission";
import { useCanWrite, useScopeUnit } from "~/features/shell";

function CentralPageRoute() {
  const unit = useScopeUnit();
  const canChange = useCanWrite("/admissions/foundation-page", "admission.central_page.update");
  return <CentralPage key={unit} unit={unit} canChange={canChange} />;
}

export const Route = createFileRoute("/admissions/foundation-page")({
  component: CentralPageRoute,
});
