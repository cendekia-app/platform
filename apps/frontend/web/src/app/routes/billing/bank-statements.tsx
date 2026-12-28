import { createFileRoute } from "@tanstack/react-router";

import { StatementPage } from "~/features/fees";
import { useCanAct, useIsReleased, useScopeUnit } from "~/features/shell";

function BankStatements() {
  const unit = useScopeUnit();
  const importing = useCanAct("/billing/bank-statements", "finance.gateway_bank_import.create");
  const collecting = useCanAct("/billing/bank-statements", "finance.fee_payment.record");
  const enabled = useIsReleased("finance.fees");
  return (
    <StatementPage
      key={unit}
      unit={unit}
      canImport={enabled && importing}
      canConfirm={enabled && importing && collecting}
    />
  );
}

export const Route = createFileRoute("/billing/bank-statements")({ component: BankStatements });
