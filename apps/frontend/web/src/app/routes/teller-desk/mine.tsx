import { createFileRoute } from "@tanstack/react-router";

import { TellerHistoryPage } from "~/features/teller";
export const Route = createFileRoute("/teller-desk/mine")({ component: TellerHistoryPage });
