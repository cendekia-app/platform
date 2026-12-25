import type { StaffSignals } from "@cendekia/api-client/finance";
import { m } from "@cendekia/i18n/messages";

export type Signal = {
  key: string;
  label: string;
  hint: string;
  /** Left out by the server when it could not be counted; never shown as zero. */
  count?: number;
  amount?: number;
};

/** What the week recorded about one person, as the principal reads it: counts first, then the money behind them. */
export function signalsOf(staff: StaffSignals): Signal[] {
  const corrected =
    staff.correctionUpAmount === undefined && staff.correctionDownAmount === undefined
      ? undefined
      : (staff.correctionUpAmount ?? 0) + (staff.correctionDownAmount ?? 0);
  return [
    {
      key: "reversal",
      label: m.sr_reversal(),
      hint: m.weekly_report_desc_reversals(),
      count: staff.reversalCount,
      amount: staff.reversalAmount,
    },
    {
      key: "correction",
      label: m.sr_correction(),
      hint: m.weekly_report_desc_corrections(),
      count: staff.correctionCount,
      amount: corrected,
    },
    {
      key: "shortage",
      label: m.sr_short(),
      hint: m.sr_short_hint(),
      count: staff.shortageCount,
      amount: staff.shortageAmount,
    },
    {
      key: "surplus",
      label: m.sr_over(),
      hint: m.sr_over_hint(),
      count: staff.surplusCount,
      amount: staff.surplusAmount,
    },
    {
      key: "dispute-holder",
      label: m.sr_dispute_holder(),
      hint: m.sr_dispute_holder_hint(),
      count: staff.disputedAsHolderCount,
    },
    {
      key: "dispute-counter",
      label: m.sr_dispute_counter(),
      hint: m.sr_dispute_counter_hint(),
      count: staff.disputedAsCounterCount,
    },
    {
      key: "late",
      label: m.sr_late(),
      hint: m.weekly_report_desc_late(),
      count: staff.lateHandoverCount,
    },
    {
      key: "pin",
      label: m.sr_pin(),
      hint: m.weekly_report_desc_pin(),
      count: staff.pinFailureCount,
    },
    {
      key: "declined",
      label: m.sr_rejected(),
      hint: m.sr_rejected_hint(),
      count: staff.declinedOrExpiredDeductionCount,
    },
  ];
}

export const noted = (staff: StaffSignals) => signalsOf(staff).filter((signal) => signal.count);
const total = (staff: StaffSignals) => noted(staff).reduce((sum, s) => sum + (s.count ?? 0), 0);

/** People with something to ask about come first; the rest keep the server's order. */
export function byNotes(staff: readonly StaffSignals[]) {
  return staff.toSorted((a, b) => total(b) - total(a));
}
