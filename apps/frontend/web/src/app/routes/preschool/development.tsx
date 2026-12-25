import { createFileRoute } from "@tanstack/react-router";

import { GrowthPage } from "~/features/preschool";
import { useScopeUnit } from "~/features/shell";

export const Route = createFileRoute("/preschool/development")({
  component: function DevelopmentRoute() {
    return <GrowthPage unit={useScopeUnit()} />;
  },
});
