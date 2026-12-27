import { createFileRoute } from "@tanstack/react-router";

import { OnwardPage } from "~/features/admission";
import { useCanWrite, useScopeUnit } from "~/features/shell";

function OnwardRoute() {
  const unit = useScopeUnit();
  const canSend = useCanWrite("/admissions/onward", "admission.onward.create");
  return <OnwardPage key={unit} unit={unit} canSend={canSend} />;
}

export const Route = createFileRoute("/admissions/onward")({ component: OnwardRoute });
