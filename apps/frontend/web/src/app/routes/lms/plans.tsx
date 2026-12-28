import { formatIsoDate } from "@cendekia/i18n";
import { createFileRoute } from "@tanstack/react-router";
import { useState } from "react";

import { PlansPage } from "~/features/learning";
import { useCanWrite, useScopeUnit } from "~/features/shell";

const path = "/lms/plans";
function PlansRoute() {
  const [today] = useState(() => formatIsoDate(new Date()));
  return (
    <PlansPage
      unit={useScopeUnit()}
      canWrite={useCanWrite(path, "learning.plan.update")}
      today={today}
    />
  );
}
export const Route = createFileRoute("/lms/plans")({ component: PlansRoute });
