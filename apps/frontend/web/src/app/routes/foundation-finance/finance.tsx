import { m } from "@cendekia/i18n/messages";
import { createFileRoute } from "@tanstack/react-router";

import { FoundationStatementsPage } from "~/features/accounting";

import { ForFoundation } from "../-for-foundation";

const FinanceRoute = () => (
  <ForFoundation title={m.acc_group_title()}>
    {(foundation) => <FoundationStatementsPage foundation={foundation} />}
  </ForFoundation>
);

export const Route = createFileRoute("/foundation-finance/finance")({ component: FinanceRoute });
