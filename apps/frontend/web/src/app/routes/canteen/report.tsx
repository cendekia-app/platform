import { createFileRoute } from "@tanstack/react-router";

import { ReportPage } from "~/features/canteen";
import { useScopeUnit } from "~/features/shell";

const ReportRoute = () => <ReportPage unit={useScopeUnit()} />;
export const Route = createFileRoute("/canteen/report")({ component: ReportRoute });
