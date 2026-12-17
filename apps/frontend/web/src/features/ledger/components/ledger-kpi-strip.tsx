import { m } from "@cendekia/i18n/messages";
import { Sparkline } from "@cendekia/ui/charts/sparkline";
import { Tags } from "@cendekia/ui/components/tag";
import {
  ArrowDownLeftIcon,
  ArrowUpRightIcon,
  BuildingLibraryIcon,
  ShoppingBagIcon,
} from "@heroicons/react/20/solid";
import { useMemo } from "react";

import { KpiStrip, type Kpi } from "~/components/common/kpi-strip";
import { Money } from "~/components/dashboard/money";

import type { BankDepositSummary, DailyFlowPoint, TodaySummary } from "../model/ledger-repository";

const INFLOW_ICON = <ArrowDownLeftIcon />;
const SPENT_ICON = <ShoppingBagIcon />;
const OUTFLOW_ICON = <ArrowUpRightIcon />;
const BANK_ICON = <BuildingLibraryIcon />;

export function LedgerKpiStrip({
  summary,
  dailyFlow,
  bankDeposit,
}: {
  summary: TodaySummary;
  dailyFlow: readonly DailyFlowPoint[];
  bankDeposit: BankDepositSummary;
}) {
  const items: Kpi[] = useMemo(
    () => [
      {
        label: m.ledger_kpi_inflow(),
        value: <Money value={summary.inflow} size="lg" />,
        icon: INFLOW_ICON,
        aside: (
          <span className="text-primary">
            <Sparkline values={dailyFlow.map((d) => d.moneyIn)} width={64} height={20} />
          </span>
        ),
      },
      {
        label: m.ledger_kpi_spent(),
        value: <Money value={summary.spent} size="lg" />,
        icon: SPENT_ICON,
        aside: (
          <span className="text-faint-foreground">
            <Sparkline values={dailyFlow.map((d) => d.spend)} width={64} height={20} />
          </span>
        ),
      },
      {
        label: m.ledger_kpi_outflow(),
        value: <Money value={summary.outflow} size="lg" />,
        icon: OUTFLOW_ICON,
        aside: (
          <span className="text-faint-foreground">
            <Sparkline values={dailyFlow.map((d) => d.moneyOut + 1)} width={64} height={20} />
          </span>
        ),
      },
      {
        label: m.ledger_kpi_bank(),
        value: <Money value={bankDeposit.amount} size="lg" />,
        icon: BANK_ICON,
        foot: <Tags items={[bankDeposit.account, bankDeposit.at, m.ledger_bank_reconciled()]} />,
      },
    ],
    [summary, dailyFlow, bankDeposit],
  );

  return <KpiStrip items={items} />;
}
