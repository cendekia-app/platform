import { createFileRoute } from "@tanstack/react-router";

import { UnitsPage } from "~/features/master-data";
export const Route = createFileRoute("/institution/units")({ component: UnitsPage });
