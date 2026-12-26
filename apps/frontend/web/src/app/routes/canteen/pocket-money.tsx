import { createFileRoute } from "@tanstack/react-router";

import { PocketPage } from "~/features/canteen";
import { useCanDecide, useCanWrite, useScopeUnit } from "~/features/shell";

const path = "/canteen/pocket-money";
function PocketRoute() {
  const unit = useScopeUnit();
  const can = {
    record: useCanWrite(path, "canteen.pocket.create"),
    limit: useCanWrite(path, "canteen.limit.update"),
    ask: useCanWrite(path, "canteen.correction.create"),
    decide: useCanDecide(path, "canteen.correction.approve"),
    rules: useCanWrite(path, "canteen.rules.update"),
  };
  return <PocketPage unit={unit} can={can} />;
}
export const Route = createFileRoute("/canteen/pocket-money")({ component: PocketRoute });
