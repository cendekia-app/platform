import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Tags } from "@cendekia/ui/components/tag";
import { cn } from "@cendekia/ui/lib/utils";
import { ClockIcon } from "@heroicons/react/24/outline";
import { createElement, useState } from "react";

import { CHILD_LEDGER } from "../hooks/demo-family";
import type { PassbookKind } from "../model/family-repository";
import { FamilyLiveGate } from "./family-live-gate";
import { categoryLabel } from "./transaction-labels";

const CLOCK_ICON = <ClockIcon />;
const HISTORY_KIND_OPTIONS: { value: PassbookKind; label: string }[] = [
  { value: "all", label: m.portal_all() },
  { value: "in", label: m.portal_saved() },
  { value: "out", label: m.portal_used() },
];

export function StudentHistoryPage() {
  if (import.meta.env.VITE_API_MOCK !== "true") {
    return <FamilyLiveGate title={m.family_passbook_subtitle()} />;
  }
  return <StudentHistoryView />;
}

export function StudentHistoryView() {
  const [kind, setKind] = useState<PassbookKind>("all");
  const rows = CHILD_LEDGER.filter((tx) => tx.balance !== null).filter(
    (tx) => kind === "all" || (kind === "in" ? tx.amount > 0 : tx.amount < 0),
  );

  const kindSwitch = createElement(Segmented<PassbookKind>, {
    size: "sm",
    value: kind,
    onChange: setKind,
    options: HISTORY_KIND_OPTIONS,
  });

  return (
    <Page>
      <PageHeader title={m.family_passbook_subtitle()} />
      <Block>
        <Card>
          <CardHeader icon={CLOCK_ICON} title={m.portal_my_money()} actions={kindSwitch} />
          <ul className="divide-y">
            {rows.map((tx) => (
              <li key={`${tx.day}-${tx.at}`} className="flex items-center gap-3 px-4 py-3">
                <div className="min-w-0 flex-1">
                  <div className="truncate text-sm text-foreground">{tx.title}</div>
                  <Tags items={[tx.day, tx.at, categoryLabel(tx.category)]} />
                </div>
                <span
                  className={cn(
                    "text-sm font-medium tabular",
                    tx.amount > 0 ? "text-success-ink" : "text-foreground",
                  )}
                >
                  {tx.amount > 0 ? "+" : "−"}
                  {formatRupiah(Math.abs(tx.amount))}
                </span>
              </li>
            ))}
          </ul>
        </Card>
      </Block>
    </Page>
  );
}
