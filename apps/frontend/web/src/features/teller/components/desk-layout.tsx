import { formatDate, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { Tag } from "@cendekia/ui/components/tag";
import { Link } from "@tanstack/react-router";
import type { ReactNode } from "react";

import { Page, PageHeader } from "~/components/page/page";

import type { Transaction } from "../model/teller-repository";
import { Avatar } from "./student-avatar";
export const day = formatDate(new Date("2026-11-09"), { weekday: true });
export function DeskLayout({
  title,
  actions,
  children,
}: {
  title: string;
  actions?: ReactNode;
  children?: ReactNode;
}) {
  return (
    <Page className="text-sm wrap-anywhere">
      <PageHeader
        title={title}
        actions={actions}
        meta={children ? [day, title === m.teller_cash() ? m.teller_due() : null] : []}
      />
      {children ?? <Card className="p-5">{m.teller_offline()}</Card>}
    </Page>
  );
}
export function CashLink({ primary = false }: { primary?: boolean }) {
  return (
    <Button
      variant={primary ? "primary" : "link"}
      asChild
      className="h-auto max-w-full py-2 whitespace-normal"
    >
      <Link to="/teller-desk/handover" search={true}>
        {m.teller_count()}
      </Link>
    </Button>
  );
}
export function Transactions({
  rows,
  compact = false,
}: {
  rows: Transaction[];
  compact?: boolean;
}) {
  return (
    <table className="w-full table-fixed text-start text-sm">
      <thead className="text-muted-foreground">
        <tr className="border-b">
          <th className="w-1/6 py-2 text-start">{m.teller_time()}</th>
          <th className="text-start">{m.teller_student()}</th>
          {!compact && (
            <>
              <th className="hidden text-start @3xl:table-cell">{m.teller_kind()}</th>
              <th className="hidden text-start @3xl:table-cell">{m.teller_method()}</th>
            </>
          )}
          <th className="w-1/3 text-end">{m.teller_value()}</th>
        </tr>
      </thead>
      <tbody className="divide-y">
        {rows.map((row) => {
          const deposit = row.kind === "deposit";
          const product = deposit ? m.teller_deposit() : m.teller_product();
          const method = row.qr ? m.teller_qr() : m.teller_manual();
          return (
            <tr key={row.id} className="hover:bg-subtle">
              <td className="text-muted-foreground tabular">{row.at}</td>
              <td className="py-3">
                <div className="flex flex-wrap items-center gap-2">
                  <Avatar
                    aria-hidden="true"
                    className="hidden @xl:inline-grid"
                    index={row.portrait}
                    size="sm"
                  />
                  <span>
                    {row.name} <Tag>{row.group}</Tag>
                  </span>
                </div>
                {!compact && (
                  <span className="text-muted-foreground @3xl:hidden">
                    {product} · {method}
                  </span>
                )}
              </td>
              {!compact && (
                <>
                  <td className="hidden @3xl:table-cell">{product}</td>
                  <td className="hidden @3xl:table-cell">{method}</td>
                </>
              )}
              <td className="text-end font-medium tabular">
                <span className={deposit ? "text-success-ink" : undefined}>
                  {deposit ? "+" : "−"}
                  {formatRupiah(row.amount)}
                </span>
              </td>
            </tr>
          );
        })}
      </tbody>
    </table>
  );
}
