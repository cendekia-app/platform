import { createFileRoute } from "@tanstack/react-router";

import { CirculationPage } from "~/features/library";
import { useScopeUnit } from "~/features/shell";

const CirculationRoute = () => <CirculationPage unit={useScopeUnit()} />;
export const Route = createFileRoute("/library/circulation")({ component: CirculationRoute });
