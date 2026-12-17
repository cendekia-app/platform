import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";

import type { LedgerKind } from "../model/ledger-repository";

type BadgeTone = "success" | "info" | "warning" | "neutral" | "danger";

const TONE: Record<LedgerKind, BadgeTone> = {
  handover: "success",
  deposit: "info",
  spend: "neutral",
  withdrawal: "warning",
  bank: "neutral",
  reversal: "danger",
};

export function formatSignedRupiah(amount: number): string {
  if (amount > 0) return `+${formatRupiah(amount)}`;
  if (amount < 0) return `−${formatRupiah(Math.abs(amount))}`;
  return formatRupiah(0);
}

export function ledgerKindLabel(kind: LedgerKind): string {
  switch (kind) {
    case "handover":
      return m.ledger_kind_handover();
    case "deposit":
      return m.ledger_kind_deposit();
    case "spend":
      return m.ledger_kind_spend();
    case "withdrawal":
      return m.ledger_kind_withdrawal();
    case "bank":
      return m.ledger_kind_bank();
    case "reversal":
      return m.ledger_kind_reversal();
  }
}

export function LedgerKindBadge({ kind }: { kind: LedgerKind }) {
  return <Badge tone={TONE[kind]}>{ledgerKindLabel(kind)}</Badge>;
}
