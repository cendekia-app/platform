import { formatDate, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";

import type { Policy, PolicyValue } from "./settings-repository";

type Key = Policy["key"];
export type Group = "deposit" | "debit" | "close" | "attendance" | "student";

const catalogue: Record<Key, { group: Group; label: () => string }> = {
  "finance.collection_channels": { group: "deposit", label: m.policy_collection_channels },
  "finance.deposit_line_max_amount": { group: "deposit", label: m.policy_deposit_line_max },
  "finance.receipt_channels": { group: "deposit", label: m.policy_receipt_channels },
  "finance.withdrawals_enabled": { group: "debit", label: m.policy_withdrawals_enabled },
  "finance.withdrawal_max_amount": { group: "debit", label: m.policy_withdrawal_max },
  "finance.deduction_max_amount": { group: "debit", label: m.policy_deduction_max },
  "finance.deduction_expiry_days": { group: "debit", label: m.policy_deduction_expiry },
  "finance.dormant_after_days": { group: "debit", label: m.policy_dormant },
  "finance.handover_due_time": { group: "close", label: m.policy_handover_due },
  "finance.day_close_time": { group: "close", label: m.policy_day_close },
  "finance.cash_denominations": { group: "close", label: m.policy_denominations },
  "finance.school_week": { group: "close", label: m.policy_school_week },
  "attendance.calendar_confirmed": { group: "attendance", label: m.policy_attendance_confirmed },
  "attendance.school_week": { group: "attendance", label: m.policy_attendance_week },
  "attendance.holidays": { group: "attendance", label: m.policy_attendance_holidays },
  "attendance.correction_school_days": {
    group: "attendance",
    label: m.policy_attendance_window,
  },
  "people.nis_auto_number": { group: "student", label: m.policy_nis_auto },
};

export const groups: { key: Group; label: () => string }[] = [
  { key: "close", label: m.policy_group_close },
  { key: "deposit", label: m.policy_group_deposit },
  { key: "debit", label: m.policy_group_debit },
  { key: "attendance", label: m.policy_group_attendance },
  { key: "student", label: m.policy_group_student },
];

/** A key the screen does not know yet still shows, under its own name. */
export const policyLabel = (key: Key) => catalogue[key]?.label() ?? key;
export const policyGroup = (key: Key): Group => catalogue[key]?.group ?? "close";

const options: Record<string, () => string> = {
  collective: m.policy_option_collective,
  teller: m.policy_option_teller,
  print: m.policy_option_print,
  email: m.policy_option_email,
};
export const optionLabel = (option: string) => options[option]?.() ?? option;

export const weekdayLabel = (day: number) =>
  [
    m.policy_day_1,
    m.policy_day_2,
    m.policy_day_3,
    m.policy_day_4,
    m.policy_day_5,
    m.policy_day_6,
    m.policy_day_7,
  ][day - 1]?.() ?? String(day);

export const denominationLabel = (d: { value: number; form: string }) =>
  (d.form === "coin" ? m.policy_coin : m.policy_note)({ amount: formatRupiah(d.value) });

export const clock = (time: string) => m.policy_wib({ time: time.replace(":", ".") });

/** A school day as people read it. Noon keeps the calendar day in every Indonesian time zone. */
export const schoolDay = (day: string) =>
  formatDate(new Date(`${day}T12:00:00+07:00`), { month: "short" });

/** Today in Western Indonesia Time, the day the server checks an effective date against. */
export const jakartaToday = (now: Date = new Date()) =>
  new Intl.DateTimeFormat("en-CA", { timeZone: "Asia/Jakarta" }).format(now);

function weekdays(days: number[]) {
  const sorted = days.toSorted((a, b) => a - b);
  const [first, last] = [sorted[0]!, sorted.at(-1)!];
  return sorted.length > 2 && last - first === sorted.length - 1
    ? `${weekdayLabel(first)}–${weekdayLabel(last)}`
    : sorted.map(weekdayLabel).join(", ");
}

/** A yes or no in the words of its key. */
export function booleanText(key: Key | undefined, value: boolean) {
  if (key === "attendance.calendar_confirmed")
    return value ? m.policy_confirmed() : m.policy_unconfirmed();
  return value ? m.policy_yes() : m.policy_no();
}

/** Consecutive days read as one range, first and last day included. */
export function dateRanges(dates: readonly string[]): { from: string; through: string }[] {
  const ranges: { from: string; through: string }[] = [];
  for (const day of dates.toSorted()) {
    const last = ranges.at(-1);
    if (last && nextDay(last.through) === day) last.through = day;
    else ranges.push({ from: day, through: day });
  }
  return ranges;
}
const nextDay = (day: string) =>
  new Date(Date.parse(`${day}T00:00:00Z`) + 86_400_000).toISOString().slice(0, 10);

/** Every day from the first to the last, both included. */
export function daysBetween(from: string, through: string): string[] {
  const days: string[] = [];
  for (let day = from; day <= through; day = nextDay(day)) days.push(day);
  return days;
}
export const rangeText = ({ from, through }: { from: string; through: string }) =>
  from === through
    ? schoolDay(from)
    : m.policy_date_range({ from: schoolDay(from), through: schoolDay(through) });

/** One line that says what a value means. */
export function valueText(value: PolicyValue, key?: Key): string {
  if (value.choices) return value.choices.map(optionLabel).join(", ");
  if (value.amount !== undefined) return formatRupiah(value.amount);
  if (value.noLimit) return m.policy_no_limit();
  if (value.timeOfDay) return clock(value.timeOfDay);
  if (value.weekdays) return weekdays(value.weekdays);
  if (value.integer !== undefined) return m.policy_days({ count: value.integer });
  if (value.boolean !== undefined) return booleanText(key, value.boolean);
  if (value.denominations) {
    const coins = value.denominations.filter((d) => d.form === "coin").length;
    return m.policy_cash_count({ notes: value.denominations.length - coins, coins });
  }
  if (value.dates) {
    const ranges = dateRanges(value.dates);
    return ranges.length > 2
      ? m.policy_days({ count: value.dates.length })
      : ranges.map(rangeText).join(", ") || m.policy_no_dates();
  }
  return value.choice ? optionLabel(value.choice) : "-";
}

/** The parts of a list value, so two values can be compared item by item. */
export function valueItems(value: PolicyValue): string[] {
  if (value.dates) return dateRanges(value.dates).map(rangeText);
  return value.denominations?.map(denominationLabel) ?? [];
}
