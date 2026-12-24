import { createFileRoute } from "@tanstack/react-router";

import { useCanDecide, useScopeUnit } from "~/features/shell";
import { CirclesPage } from "~/features/tahfizh";

export const Route = createFileRoute("/tahfizh/circles")({
  component: function CirclesRoute() {
    const canWrite = useCanDecide("/tahfizh/circles", "tahfizh.halaqah.update");
    return <CirclesPage unit={useScopeUnit()} canWrite={canWrite} />;
  },
});
