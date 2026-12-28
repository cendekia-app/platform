import { createFileRoute } from "@tanstack/react-router";

import { HealthPage } from "~/features/boarding";
import { useScopeUnit } from "~/features/shell";

export const Route = createFileRoute("/boarding/health")({
  component: function HealthRoute() {
    return <HealthPage unit={useScopeUnit()} />;
  },
});
