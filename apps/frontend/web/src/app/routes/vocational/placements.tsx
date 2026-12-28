import { createFileRoute } from "@tanstack/react-router";

import { useCanWrite, useScopeUnit } from "~/features/shell";
import { PlacementsPage } from "~/features/vocational";

const path = "/vocational/placements";
function PlacementsRoute() {
  const unit = useScopeUnit();
  const can = {
    place: useCanWrite(path, "vocational.placement.update"),
    supervise: useCanWrite(path, "vocational.supervision.update"),
  };
  return <PlacementsPage unit={unit} can={can} />;
}
export const Route = createFileRoute("/vocational/placements")({ component: PlacementsRoute });
