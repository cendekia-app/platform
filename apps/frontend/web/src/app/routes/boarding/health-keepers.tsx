import { createFileRoute } from "@tanstack/react-router";

import { KeepersPage } from "~/features/boarding";
import { useCanDecide, useScopeUnit } from "~/features/shell";

export const Route = createFileRoute("/boarding/health-keepers")({
  component: function KeepersRoute() {
    const canWrite = useCanDecide("/boarding/health-keepers", "boarding.health_keeper.update");
    return <KeepersPage unit={useScopeUnit()} canWrite={canWrite} />;
  },
});
