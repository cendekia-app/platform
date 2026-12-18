import { m } from "@cendekia/i18n/messages";

import { TxTable } from "~/components/common/tx-table";

import { findReversalFor, type LedgerEntry } from "../model/ledger-repository";
import { formatSignedRupiah, ledgerKindLabel } from "./ledger-kind-badge";
export function LedgerTable({
  rows,
  allRows,
  onSelect,
}: {
  rows: readonly LedgerEntry[];
  allRows: readonly LedgerEntry[];
  onSelect: (entry: LedgerEntry) => void;
}) {
  if (rows.length === 0) {
    return (
      <p className="px-4 py-8 text-center text-sm text-muted-foreground">{m.ledger_empty()}</p>
    );
  }

  const transactions = rows.map((entry) => {
    const reversal = findReversalFor(allRows, entry.id);
    return {
      ...entry,
      kindLabel: ledgerKindLabel(entry.kind),
      action: { label: m.ledger_row_open({ title: entry.title }), open: () => onSelect(entry) },
      status: reversal ? m.ledger_detail_reversed_by({ id: reversal.id }) : undefined,
    };
  });
  return (
    <TxTable
      rows={transactions}
      showDay
      formatAmount={formatSignedRupiah}
      columns={[
        m.ledger_col_time(),
        m.ledger_col_description(),
        m.ledger_col_kind(),
        m.ledger_col_recorded_by(),
        m.ledger_col_amount(),
      ]}
    />
  );
}
