import { createFileRoute } from "@tanstack/react-router";

import { LiveWeekly } from "~/features/reports";
export const Route = createFileRoute("/bookkeeping/weekly")({ component: LiveWeekly });
