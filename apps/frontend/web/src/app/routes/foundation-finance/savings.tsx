import { m } from "@cendekia/i18n/messages";
import { createFileRoute } from "@tanstack/react-router";

import { LiveReports } from "~/features/reports";

import { ForFoundation } from "../-for-foundation";

const SavingsRoute = () => (
  <ForFoundation title={m.sr_board()}>
    {() => <LiveReports board canExport={false} />}
  </ForFoundation>
);

export const Route = createFileRoute("/foundation-finance/savings")({ component: SavingsRoute });
