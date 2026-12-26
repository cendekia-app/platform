import { Badge, type BadgeTone } from "@cendekia/ui/components/badge";

export type HandoverStatus = "with-teacher" | "to-count" | "mismatch" | "posted";
export type WithdrawalStatus = "review" | "approval" | "ready" | "paid" | "rejected";
export type TxKind = "handover" | "deposit" | "spend" | "withdrawal" | "bank";

const HANDOVER_STATUS: Record<HandoverStatus, { label: string; tone: BadgeTone }> = {
  "with-teacher": { label: "Di wali kelas", tone: "neutral" },
  "to-count": { label: "Perlu dihitung", tone: "info" },
  mismatch: { label: "Ada selisih", tone: "warning" },
  posted: { label: "Masuk saldo", tone: "success" },
};

const WITHDRAWAL_STATUS: Record<WithdrawalStatus, { label: string; tone: BadgeTone }> = {
  review: { label: "Perlu diperiksa", tone: "info" },
  approval: { label: "Menunggu kepala sekolah", tone: "warning" },
  ready: { label: "Siap dibayar", tone: "success" },
  paid: { label: "Sudah dibayar", tone: "neutral" },
  rejected: { label: "Ditolak", tone: "danger" },
};

const TX_KIND: Record<TxKind, { label: string; tone: BadgeTone }> = {
  handover: { label: "Serah terima", tone: "success" },
  deposit: { label: "Setoran", tone: "info" },
  spend: { label: "Pemakaian", tone: "neutral" },
  withdrawal: { label: "Penarikan", tone: "warning" },
  bank: { label: "Setor bank", tone: "neutral" },
};

/** Solid fills for segment bars and column accents, per handover stage. */
export const HANDOVER_FILL: Record<HandoverStatus, { bar: string; dot: string; line: string }> = {
  "with-teacher": {
    bar: "bg-border-strong",
    dot: "bg-faint-foreground",
    line: "border-faint-foreground",
  },
  "to-count": { bar: "bg-primary", dot: "bg-primary", line: "border-primary" },
  mismatch: { bar: "bg-warning", dot: "bg-warning", line: "border-warning" },
  posted: { bar: "bg-success", dot: "bg-success", line: "border-success" },
};

export function HandoverBadge({ status, late }: { status: HandoverStatus; late?: boolean }) {
  if (late) return <Badge tone="danger">Terlambat</Badge>;
  const entry = HANDOVER_STATUS[status];
  return <Badge tone={entry.tone}>{entry.label}</Badge>;
}

export function WithdrawalBadge({ status }: { status: WithdrawalStatus }) {
  const entry = WITHDRAWAL_STATUS[status];
  return <Badge tone={entry.tone}>{entry.label}</Badge>;
}

export function TxBadge({ kind }: { kind: TxKind }) {
  const entry = TX_KIND[kind];
  return <Badge tone={entry.tone}>{entry.label}</Badge>;
}
