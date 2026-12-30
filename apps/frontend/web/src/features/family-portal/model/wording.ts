import type { MyChild } from "@cendekia/api-client/access";
import type { ChildDay, NewLeaveNotice } from "@cendekia/api-client/attendance";
import type { ServiceHours } from "@cendekia/api-client/communication";
import type { ChildMovementKind } from "@cendekia/api-client/finance";
import { zoneLabel } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import type { BadgeTone } from "@cendekia/ui/components/badge";

import { asTimeZone } from "~/lib/pin-lock";
import { daySpan } from "~/lib/week";
import { weekdaysText } from "~/lib/weekdays";

/** The portal's name for whoever reads it. Until that is known, or with nothing to read, only the product's. */
export function portalTitle(people: readonly Pick<MyChild, "self">[] | undefined) {
  if (!people?.length) return m.app_name();
  return people[0]?.self ? m.my_record() : m.my_children();
}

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

export const leaveKind = { sakit: m.presence_sakit, izin: m.presence_izin };

export const leaveLine = ({ kind, firstDay, lastDay }: Omit<NewLeaveNotice, "reason">) =>
  m.leave_line({ kind: leaveKind[kind](), days: daySpan(firstDay, lastDay) });

export const clock = (time: string) => time.replace(":", ".");

export const hoursText = ({ days, opensAt, closesAt, timeZone }: ServiceHours) =>
  m.msg_hours({
    days: weekdaysText(days),
    from: clock(opensAt),
    until: clock(closesAt),
    zone: zoneLabel[asTimeZone(timeZone)],
  });
