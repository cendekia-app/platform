import { createFileRoute } from "@tanstack/react-router";

import { AccommodationsPage } from "~/features/inclusive";
import { useScopeUnit } from "~/features/shell";

export const Route = createFileRoute("/inclusive/accommodations")({
  component: function AccommodationsRoute() {
    return <AccommodationsPage unit={useScopeUnit()} />;
  },
});
