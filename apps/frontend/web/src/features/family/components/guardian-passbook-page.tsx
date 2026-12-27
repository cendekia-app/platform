import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { Block, Page } from "@cendekia/ui/components/page";
import { Segmented } from "@cendekia/ui/components/segmented";
import { BookOpenIcon } from "@heroicons/react/24/outline";
import { useMemo, useState } from "react";

import { ExportMenu } from "~/components/data-transfer/export-menu";

import { demoFamilyData } from "../hooks/demo-family";
import { filterPassbook, type PassbookKind, type PassbookMonth } from "../model/family-repository";
import { ChildHeader } from "./child-header";
import { FamilyLiveGate } from "./family-live-gate";
import { categoryLabel, transactionStatus } from "./transaction-labels";

const BOOK_ICON = <BookOpenIcon />;

export function GuardianPassbookPage({ unitName }: { unitName?: string | null }) {
  if (import.meta.env.VITE_API_MOCK !== "true") {
    return <FamilyLiveGate title={m.nav_passbook()} />;
  }
  return <GuardianPassbookView unitName={unitName} />;
}

export function GuardianPassbookView({ unitName }: { unitName?: string | null }) {
  const { child, ledger } = demoFamilyData(unitName);
  const [month, setMonth] = useState<PassbookMonth>("nov");
  const [kind, setKind] = useState<PassbookKind>("all");
  const rows = filterPassbook(ledger, month, kind);

  const monthSwitch = useMemo(
    () => (
      <Segmented
        size="sm"
        value={month}
        onChange={setMonth}
        options={[
          { value: "nov", label: m.portal_november() },
          { value: "okt", label: m.portal_october() },
        ]}
      />
    ),
    [month],
  );

  return (
    <Page>
      <Block className="mb-2 flex flex-col gap-3 sm:flex-row sm:items-end">
        <div className="min-w-0 flex-1">
          <ChildHeader child={child} subtitle={m.family_passbook_subtitle()} />
        </div>
        <ExportMenu
          subject={m.portal_passbook({
            month: month === "nov" ? m.portal_november() : m.portal_october(),
          })}
          label={m.family_download()}
          kind="document"
        />
      </Block>
      <Block>
        <Card>
          <CardHeader icon={BOOK_ICON} title={m.portal_account_activity()} actions={monthSwitch} />
          <div className="border-b px-4 py-2.5">
            <Segmented
              size="sm"
              value={kind}
              onChange={setKind}
              options={[
                { value: "all", label: m.portal_all() },
                { value: "in", label: m.portal_deposits() },
                { value: "out", label: m.portal_spending() },
              ]}
            />
          </div>
          <DataList
            columns={[
              { label: m.portal_date(), width: "w-16" },
              { label: m.portal_transaction(), main: true },
              { label: m.portal_type(), width: "w-28", hide: "@xl" },
              { label: m.portal_amount(), width: "w-28", align: "right", strong: true },
              { label: m.portal_balance(), width: "w-28", align: "right", hide: "@lg" },
            ]}
            rows={rows.map((tx) => ({
              key: `${tx.day}-${tx.at}`,
              cells: [
                <span key="d" className="flex flex-col leading-tight">
                  <span className="text-foreground">{tx.day.split(" ").slice(1).join(" ")}</span>
                  <span className="text-xs">{tx.at}</span>
                </span>,
                <span key="t" className="flex min-w-0 items-center gap-2">
                  <span className="truncate">{tx.title}</span>
                  {tx.status && (
                    <Badge tone="warning" title={transactionStatus(tx.status)}>
                      {tx.status.includes("PIN")
                        ? m.portal_awaiting_pin()
                        : tx.balance === null
                          ? m.portal_processing()
                          : m.portal_approved()}
                    </Badge>
                  )}
                </span>,
                categoryLabel(tx.category),
                <span key="a" className={tx.amount > 0 ? "text-success-ink" : undefined}>
                  {tx.amount > 0 ? "+" : "-"}
                  {formatRupiah(Math.abs(tx.amount))}
                </span>,
                tx.balance === null ? m.portal_waiting() : formatRupiah(tx.balance),
              ],
            }))}
          />
        </Card>
      </Block>
    </Page>
  );
}
