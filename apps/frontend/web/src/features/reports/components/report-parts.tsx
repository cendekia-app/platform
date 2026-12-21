import type { MovementTotals } from "@cendekia/api-client/finance";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import type { ReactNode } from "react";
import { isValidElement, useState } from "react";

export function Grid({ headers, rows }: { headers: string[]; rows: ReactNode[][] }) {
  const counts = new Map<string, number>();
  function rowKey(row: ReactNode[]) {
    const label = row
      .map((cell) =>
        isValidElement(cell)
          ? cell.key
          : typeof cell === "string" || typeof cell === "number"
            ? cell
            : "",
      )
      .join("|");
    const occurrence = (counts.get(label) ?? 0) + 1;
    counts.set(label, occurrence);
    return label + ":" + occurrence;
  }
  if (!rows.length) return <p className="p-4 text-sm text-muted-foreground">{m.sr_empty()}</p>;
  return (
    <div className="overflow-x-auto rounded-xl border bg-card">
      <table className="w-full text-right text-sm whitespace-nowrap tabular-nums">
        <thead className="bg-muted text-muted-foreground">
          <tr>
            {headers.map((header) => (
              <th className="p-3 font-medium first:text-left" key={header}>
                {header}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {rows.map((row) => (
            <tr key={rowKey(row)} className="border-t">
              {row.map((cell, i) => (
                <td className="p-3 first:text-left" key={headers[i]}>
                  {cell}
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
export function movements(t: MovementTotals) {
  return [
    t.openingBalance,
    t.depositAmount,
    t.deductionAmount,
    t.withdrawalAmount,
    t.correctionNetAmount,
    t.payoutAmount ?? 0,
    t.closingBalance,
  ].map((n) => formatRupiah(n));
}
export function movementHeaders() {
  return [
    m.sr_opening(),
    m.sr_deposit(),
    m.sr_deduction(),
    m.sr_withdrawal(),
    m.sr_correction(),
    m.sr_payout(),
    m.sr_closing(),
  ];
}
export function usePageCursor() {
  const [cursor, set] = useState<string>();
  return {
    cursor,
    pager: (next?: string | null) => (
      <div className="flex gap-2">
        {cursor && (
          <Button variant="secondary" onClick={() => set(undefined)}>
            {m.sr_first()}
          </Button>
        )}
        {next && (
          <Button variant="secondary" onClick={() => set(next)}>
            {m.sr_next()}
          </Button>
        )}
      </div>
    ),
  };
}
export function Wait({
  query,
  missing = false,
}: {
  query: { isError: boolean; refetch: () => unknown };
  missing?: boolean;
}) {
  return query.isError ? (
    <div role="alert">
      {missing ? m.sr_missing() : m.sr_error()}{" "}
      <Button variant="secondary" onClick={() => void query.refetch()}>
        {m.ledger_retry()}
      </Button>
    </div>
  ) : (
    <output>{m.sr_loading()}</output>
  );
}
export function stateLabel(status: string) {
  if (status === "locked") return m.sr_locked();
  return status === "awaiting_close" ? m.sr_waiting() : m.sr_none();
}
export function roleLabel(role: string) {
  return role === "principal" ? m.sr_principal() : m.sr_treasurer();
}
