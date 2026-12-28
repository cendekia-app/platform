import type { FeePlan, FeeSchedule } from "@cendekia/api-client/finance";
import { formatDate, formatMonthYear } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";

const noon = (day: string) => new Date(`${day}T05:00:00Z`);
/** "28 Desember 2026" from a school date, whatever the reader's own time zone. */
export const dayText = (day: string) => formatDate(noon(day));
export const shortDay = (day: string) => formatDate(noon(day), { month: "short" });
export const monthText = (month: string) => formatMonthYear(noon(`${month}-15`));

/** "Desember 2026", "Cicilan 2" or "Sekali bayar" for a bill's place in its plan. */
export function periodText(occurrence: string) {
  if (/^\d{4}-\d{2}$/.test(occurrence)) return monthText(occurrence);
  const term = /^term_(\d{2})$/.exec(occurrence)?.[1];
  return term ? m.fee_term({ number: Number(term) }) : m.fee_once();
}

function nextMonth(month: string, by = 1) {
  const [year = 0, number = 1] = month.split("-").map(Number);
  return new Date(Date.UTC(year, number - 1 + by, 1)).toISOString().slice(0, 7);
}

/** Months from one school date to another, both included, never more than two school years. */
export function monthsBetween(from: string, through: string) {
  const last = through.slice(0, 7);
  const months: string[] = [];
  for (let at = from.slice(0, 7); at <= last && months.length < 24; at = nextMonth(at))
    months.push(at);
  return months;
}

type Planned = Pick<FeePlan, "kind" | "schedule" | "amount">;
/** Every bill a plan can raise, in order. */
export function periodsOf({ kind, schedule }: Planned): string[] {
  if (kind === "spp") return monthsBetween(schedule.opensOn, schedule.closesOn);
  return schedule.installments?.map(({ code }) => code) ?? ["once"];
}
export function dueOf({ schedule }: Pick<FeePlan, "schedule">, occurrence: string) {
  // The first and the last month end up inside the plan's dates, as the server does it.
  if (schedule.dueDay && /^\d{4}-\d{2}$/.test(occurrence)) {
    const due = `${occurrence}-${String(schedule.dueDay).padStart(2, "0")}`;
    if (due < schedule.opensOn) return schedule.opensOn;
    return due > schedule.closesOn ? schedule.closesOn : due;
  }
  return schedule.installments?.find(({ code }) => code === occurrence)?.dueOn ?? schedule.dueOn;
}
export function amountOf(plan: Planned, occurrence: string) {
  return plan.schedule.installments?.find(({ code }) => code === occurrence)?.amount ?? plan.amount;
}
/** The period a treasurer most likely bills now: this month, or the first one not yet due. */
export function currentPeriod(plan: Planned, today: string) {
  const periods = periodsOf(plan);
  return (
    periods.find((period) => period === today.slice(0, 7)) ??
    periods.find((period) => (dueOf(plan, period) ?? "") >= today) ??
    periods.at(-1)
  );
}

/** When a plan falls due, in a few words. */
export function dueText({ schedule }: Pick<FeePlan, "schedule">) {
  if (schedule.dueDay) return m.fee_due_day_value({ day: schedule.dueDay });
  if (schedule.installments) return m.fee_terms_value({ count: schedule.installments.length });
  return schedule.dueOn ? dayText(schedule.dueOn) : "–";
}

/** Splits a total into monthly terms; the first takes what does not divide evenly. */
export function splitTerms(
  total: number,
  count: number,
  first: string,
  opensOn: string,
): NonNullable<FeeSchedule["installments"]> {
  const each = Math.floor(total / count);
  return Array.from({ length: count }, (_, index) => {
    const dueOn = `${nextMonth(first.slice(0, 7), index)}-${first.slice(8)}`;
    return {
      code: `term_${String(index + 1).padStart(2, "0")}`,
      amount: index === 0 ? total - each * (count - 1) : each,
      dueOn,
      eligibilityOn: opensOn > dueOn ? dueOn : opensOn,
    };
  });
}
