import { m } from "@cendekia/i18n/messages";
import { Sparkline } from "@cendekia/ui/charts/sparkline";
import { Card } from "@cendekia/ui/components/card";
import { Tags } from "@cendekia/ui/components/tag";
import {
  ArrowDownLeftIcon,
  ArrowUpRightIcon,
  BuildingLibraryIcon,
  ShoppingBagIcon,
} from "@heroicons/react/20/solid";
import type { ReactNode } from "react";

import { Money } from "~/components/dashboard/money";

import type { BankDepositSummary, DailyFlowPoint, TodaySummary } from "../model/ledger-repository";

type KpiTile = {
  id: string;
  label: string;
  value: number;
  icon: ReactNode;
  aside?: ReactNode;
  foot?: ReactNode;
};

export function LedgerKpiStrip({
  summary,
  dailyFlow,
  bankDeposit,
}: {
  summary: TodaySummary;
  dailyFlow: readonly DailyFlowPoint[];
  bankDeposit: BankDepositSummary;
}) {
  const tiles: KpiTile[] = [
    {
      id: "inflow",
      label: m.ledger_kpi_inflow(),
      value: summary.inflow,
      icon: <ArrowDownLeftIcon />,
      aside: (
        <span className="text-primary">
          <Sparkline values={dailyFlow.map((d) => d.moneyIn)} width={64} height={20} />
        </span>
      ),
    },
    {
      id: "spent",
      label: m.ledger_kpi_spent(),
      value: summary.spent,
      icon: <ShoppingBagIcon />,
      aside: (
        <span className="text-faint-foreground">
          <Sparkline values={dailyFlow.map((d) => d.spend)} width={64} height={20} />
        </span>
      ),
    },
    {
      id: "outflow",
      label: m.ledger_kpi_outflow(),
      value: summary.outflow,
      icon: <ArrowUpRightIcon />,
      aside: (
        <span className="text-faint-foreground">
          <Sparkline values={dailyFlow.map((d) => d.moneyOut + 1)} width={64} height={20} />
        </span>
      ),
    },
    {
      id: "bank",
      label: m.ledger_kpi_bank(),
      value: bankDeposit.amount,
      icon: <BuildingLibraryIcon />,
      foot: <Tags items={[bankDeposit.account, bankDeposit.at, m.ledger_bank_reconciled()]} />,
    },
  ];

  return (
    <div className="grid grid-cols-2 gap-3 @4xl:grid-cols-4">
      {tiles.map((tile) => (
        <Card key={tile.id} className="@container">
          <div className="flex min-w-0 flex-1 flex-col gap-3 p-4 @3xs:gap-4 @3xs:p-5">
            <div className="flex items-start justify-between gap-3">
              <span
                aria-hidden
                className="grid size-8 shrink-0 place-items-center rounded-md bg-muted text-foreground @3xs:size-10 [&_svg]:size-4 @3xs:[&_svg]:size-5"
              >
                {tile.icon}
              </span>
              {tile.aside && <div className="flex shrink-0 items-center gap-1.5">{tile.aside}</div>}
            </div>
            <div className="flex min-w-0 flex-col gap-1.5">
              <div className="truncate text-sm text-muted-foreground">{tile.label}</div>
              <div className="min-w-0">
                <Money value={tile.value} size="lg" />
              </div>
              {tile.foot && <div className="min-w-0">{tile.foot}</div>}
            </div>
          </div>
        </Card>
      ))}
    </div>
  );
}
