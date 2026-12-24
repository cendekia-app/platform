import type { ChildDay } from "@cendekia/api-client/attendance";
import type { ChildMovementKind } from "@cendekia/api-client/finance";
import { m } from "@cendekia/i18n/messages";
import type { BadgeTone } from "@cendekia/ui/components/badge";

export const movementName: Record<ChildMovementKind, () => string> = {
  deposit: m.ledger_kind_deposit,
  withdrawal: m.ledger_kind_withdrawal,
  payout: m.sr_payout,
  deduction: m.child_move_deduction,
  correction_reversal: m.child_move_correction,
  correction_replacement: m.child_move_correction,
  migration: m.child_move_opening,
  other: m.child_move_other,
};

/** Late is present: a late day never reads as an absence. */
export function dayMark({ status, late }: ChildDay): { label: string; tone: BadgeTone } {
  if (status === "hadir")
    return late
      ? { label: m.presence_telat(), tone: "warning" }
      : { label: m.presence_hadir(), tone: "success" };
  if (status === "alpa") return { label: m.presence_alpa(), tone: "danger" };
  return { label: status === "sakit" ? m.presence_sakit() : m.presence_izin(), tone: "info" };
}
