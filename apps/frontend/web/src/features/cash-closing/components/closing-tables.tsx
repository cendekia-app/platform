import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Cell, Table } from "@cendekia/ui/components/table";
import { cn } from "@cendekia/ui/lib/utils";
import { Link } from "@tanstack/react-router";

import { Money } from "~/components/dashboard/money";

import type { ClassEnvelope, DeskHandover } from "../model/cash-closing-repository";

export function DesksStep({ desks }: { desks: readonly DeskHandover[] }) {
  return (
    <Table
      minWidth="min-w-full [&_tr>:nth-child(2)]:hidden [&_tr>:nth-child(3)]:hidden [&_tr>:nth-child(5)]:hidden @3xl:[&_tr>:nth-child(2)]:table-cell @3xl:[&_tr>:nth-child(3)]:table-cell @3xl:[&_tr>:nth-child(5)]:table-cell"
      caption={m.closing_step_desk()}
      columns={[
        { label: m.closing_col_staff() },
        { label: m.closing_col_place() },
        { label: m.closing_col_recorded(), align: "right" },
        { label: m.closing_col_handed(), align: "right" },
        { label: m.closing_col_status() },
      ]}
    >
      {desks.map((d) => {
        const matched = d.recordedAmount === d.handedAmount;
        return (
          <tr key={d.id}>
            <Cell strong>{d.staffName}</Cell>
            <Cell muted>{d.place}</Cell>
            <Cell align="right">
              <Money value={d.recordedAmount} />
            </Cell>
            <Cell align="right" strong>
              <Money value={d.handedAmount} />
            </Cell>
            <Cell>
              <Badge tone={matched ? "success" : "warning"}>
                {matched ? m.closing_status_match() : m.closing_status_pending()}
              </Badge>
            </Cell>
          </tr>
        );
      })}
    </Table>
  );
}

export function EnvelopesStep({
  envelopes,
  readHandovers,
}: {
  readHandovers: boolean;
  envelopes: readonly ClassEnvelope[];
}) {
  const hasReturned = envelopes.some((e) => e.status === "returned");
  return (
    <>
      {hasReturned && readHandovers && (
        <div className="mb-3 flex flex-wrap items-center gap-3 rounded-md bg-warning-soft/40 px-3 py-2 text-sm">
          <p className="min-w-0 flex-1">{m.closing_returned_hint()}</p>
          {envelopes
            .filter((e) => e.status === "returned")
            .map((e) => (
              <Link key={e.id} to="/savings/handovers" search={true} className="underline">
                {e.className} · {formatRupiah(e.totalAmount)}
              </Link>
            ))}
          <Button variant="secondary" asChild>
            <Link to="/savings/handovers" search={true}>
              {m.closing_open_handovers()}
            </Link>
          </Button>
        </div>
      )}
      <div className="hidden @3xl:block">
        <Table
          caption={m.closing_step_envelopes()}
          columns={[
            { label: m.closing_col_class() },
            { label: m.closing_col_homeroom() },
            { label: m.closing_col_total(), align: "right" },
            { label: m.closing_col_status() },
          ]}
        >
          {envelopes.map((e) => (
            <tr key={e.id} className={cn(e.status === "returned" && "bg-warning-soft/40")}>
              <Cell strong>{e.className}</Cell>
              <Cell muted>{e.homeroomTeacher}</Cell>
              <Cell align="right" strong>
                <Money value={e.totalAmount} />
              </Cell>
              <Cell>
                <Badge tone={e.status === "posted" ? "success" : "warning"}>
                  {e.status === "posted" ? m.closing_status_posted() : m.closing_status_returned()}
                </Badge>
              </Cell>
            </tr>
          ))}
        </Table>
      </div>
      <ul className="divide-y divide-border text-sm wrap-anywhere @3xl:hidden">
        {envelopes.map((e) => (
          <li
            key={e.id}
            className={cn(
              "flex flex-col gap-1.5 rounded-md px-2 py-3",
              e.status === "returned" && "bg-warning-soft/40",
            )}
          >
            <div className="flex flex-wrap items-center justify-between gap-2">
              <span className="font-medium">{e.className}</span>
              <Badge tone={e.status === "posted" ? "success" : "warning"}>
                {e.status === "posted" ? m.closing_status_posted() : m.closing_status_returned()}
              </Badge>
            </div>
            <div className="flex flex-wrap items-center justify-between gap-2 text-xs">
              <span className="text-muted-foreground">{e.homeroomTeacher}</span>
              <span className="font-medium tabular">
                <Money value={e.totalAmount} />
              </span>
            </div>
          </li>
        ))}
      </ul>
    </>
  );
}
