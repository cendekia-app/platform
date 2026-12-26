import { createFileRoute } from "@tanstack/react-router";

import { CoopPage } from "~/features/coop";
import { useCanWrite, useScopeUnit } from "~/features/shell";

const path = "/coop/cooperative";
const CoopRoute = () => (
  <CoopPage unit={useScopeUnit()} canSetRules={useCanWrite(path, "coop.rules.update")} />
);
export const Route = createFileRoute("/coop/cooperative")({ component: CoopRoute });
