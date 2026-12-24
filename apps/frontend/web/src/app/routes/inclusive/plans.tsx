import { createFileRoute } from "@tanstack/react-router";

import { PlansPage } from "~/features/inclusive";
import { useScopeUnit } from "~/features/shell";

export const Route = createFileRoute("/inclusive/plans")({
  component: function PlansRoute() {
    return <PlansPage unit={useScopeUnit()} />;
  },
});
