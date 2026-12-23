import { formatDate, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Avatar } from "@cendekia/ui/components/avatar";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { DataList } from "@cendekia/ui/components/data-list";
import { Page, PageHeader } from "@cendekia/ui/components/page";
import { Facts } from "@cendekia/ui/components/tag";
import { ArrowsRightLeftIcon } from "@heroicons/react/20/solid";
import { Link } from "@tanstack/react-router";
import { type ReactNode, useState } from "react";

import type { Transaction } from "../model/teller-repository";

/** The fixed day of the demo desk (sample data only). */
export const day = formatDate(new Date("2026-11-09"), { weekday: true });

export function DeskLayout({
  title,
  actions,
  due,
  sample,
  children,
}: {
  title: string;
  actions?: ReactNode;
  due?: string;
  /** The desk shows demo data (mock mode only), which it says openly. */
  sample?: boolean;
  children?: ReactNode;
}) {
  // The live desk shows the day it is opened on; only the demo desk has a fixed one.
  const [today] = useState(() => formatDate(new Date(), { weekday: true }));
  return (
    <Page className="text-sm wrap-anywhere">
      <PageHeader
        title={title}
        actions={actions}
        meta={
          children
            ? [
                sample ? day : today,
                due ? m.teller_due({ time: due }) : null,
                sample ? m.teller_sample() : null,
              ]
            : []
        }
      />
      {children ?? <Card className="p-5">{m.teller_offline()}</Card>}
    </Page>
  );
}

export function CashLink({ primary = false }: { primary?: boolean }) {
  if (primary) {
    return (
      <Button variant="primary" asChild className="ml-auto">
        <Link to="/teller-desk/handover" search={true}>
          <ArrowsRightLeftIcon />
          {m.teller_count()}
        </Link>
      </Button>
    );
  }
  return (
    <Link
      to="/teller-desk/handover"
      search={true}
      className="w-full text-left transition-colors hover:text-foreground"
    >
      {m.teller_count()}
    </Link>
  );
}

export function Transactions({
  rows,
  compact = false,
}: {
  rows: Transaction[];
  compact?: boolean;
}) {
  if (compact) {
    return (
      <DataList
        columns={[
          { label: m.teller_time(), width: "w-11" },
          { label: m.teller_student(), main: true },
          { label: m.teller_group(), width: "w-10", hide: "@md" },
          { label: m.teller_value(), width: "w-24", align: "right", strong: true },
        ]}
        rows={rows.map((row) => {
          const deposit = row.kind === "deposit";
          const product = deposit ? m.teller_deposit() : m.teller_product();
          return {
            key: row.id,
            cells: [
              row.at,
              <span key="student" className="contents">
                <Avatar aria-hidden="true" name={row.name} size="sm" />
                <span className="truncate" title={product}>
                  {row.name}
                </span>
              </span>,
              row.group,
              <span key="amount" className={deposit ? "text-success-ink" : undefined}>
                {deposit ? "+" : "−"}
                {formatRupiah(row.amount)}
              </span>,
            ],
          };
        })}
      />
    );
  }

  return (
    <div className="overflow-x-auto">
      <table className="w-full text-sm">
        <thead>
          <tr className="border-b text-left text-xs text-muted-foreground">
            <th className="py-2 pr-3 pl-4 font-normal whitespace-nowrap">{m.teller_time()}</th>
            <th className="px-3 font-normal">{m.teller_student()}</th>
            <th className="hidden px-3 font-normal @3xl:table-cell">{m.teller_kind()}</th>
            <th className="hidden px-3 font-normal @3xl:table-cell">{m.teller_method()}</th>
            <th className="pr-4 text-right font-normal whitespace-nowrap">{m.teller_value()}</th>
          </tr>
        </thead>
        <tbody className="divide-y">
          {rows.map((row) => {
            const deposit = row.kind === "deposit";
            const product = deposit ? m.teller_deposit() : m.teller_product();
            const method = row.qr ? m.teller_qr() : m.teller_manual();
            return (
              <tr key={row.id} className="hover:bg-subtle">
                <td className="py-2.5 pr-3 pl-4 whitespace-nowrap text-muted-foreground tabular">
                  {row.at}
                </td>
                <td className="px-3">
                  <div className="flex items-center gap-2.5">
                    <Avatar aria-hidden="true" name={row.name} size="sm" />
                    <div className="min-w-0 @3xl:flex @3xl:items-center @3xl:gap-2">
                      <span className="block text-foreground">{row.name}</span>
                      <span className="text-xs text-muted-foreground">
                        <Facts>{row.group}</Facts>
                        <span className="block @3xl:hidden">
                          {product} / {method}
                        </span>
                      </span>
                    </div>
                  </div>
                </td>
                <td className="hidden px-3 text-muted-foreground @3xl:table-cell">{product}</td>
                <td className="hidden px-3 @3xl:table-cell">
                  <Badge>{method}</Badge>
                </td>
                <td
                  className={`pr-4 text-right font-medium whitespace-nowrap tabular ${deposit ? "text-success-ink" : "text-foreground"}`}
                >
                  {deposit ? "+" : "−"}
                  {formatRupiah(row.amount)}
                </td>
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
}
