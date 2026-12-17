import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Cell, Table } from "@cendekia/ui/components/table";
import { cn } from "@cendekia/ui/lib/utils";

import { Money } from "~/components/dashboard/money";

import type { ClassEnvelope, DeskHandover } from "../model/cash-closing-repository";

export function DesksStep({ desks }: { desks: readonly DeskHandover[] }) {
  return (
    <>
      <div className="hidden @3xl:block">
        <Table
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
                <Cell align="right">{formatRupiah(d.recordedAmount)}</Cell>
                <Cell align="right" strong>
                  <Money value={d.handedAmount} size="md" />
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
      </div>
      <ul className="divide-y divide-border text-sm wrap-anywhere @3xl:hidden">
        {desks.map((d) => {
          const matched = d.recordedAmount === d.handedAmount;
          return (
            <li key={d.id} className="flex flex-col gap-1.5 py-3">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <span className="font-medium">{d.staffName}</span>
                <Badge tone={matched ? "success" : "warning"}>
                  {matched ? m.closing_status_match() : m.closing_status_pending()}
                </Badge>
              </div>
              <dl className="grid grid-cols-2 gap-x-3 gap-y-1 text-xs">
                <dt className="text-muted-foreground">{m.closing_col_place()}</dt>
                <dd className="text-right">{d.place}</dd>
                <dt className="text-muted-foreground">{m.closing_col_recorded()}</dt>
                <dd className="text-right tabular">{formatRupiah(d.recordedAmount)}</dd>
                <dt className="text-muted-foreground">{m.closing_col_handed()}</dt>
                <dd className="text-right font-medium tabular">{formatRupiah(d.handedAmount)}</dd>
              </dl>
            </li>
          );
        })}
      </ul>
    </>
  );
}

export function EnvelopesStep({ envelopes }: { envelopes: readonly ClassEnvelope[] }) {
  return (
    <>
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
                <Money value={e.totalAmount} size="md" />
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
              <span className="font-medium tabular">{formatRupiah(e.totalAmount)}</span>
            </div>
          </li>
        ))}
      </ul>
    </>
  );
}
