import { m } from "@cendekia/i18n/messages";
import { getLocale } from "@cendekia/i18n/runtime";

import { asRupiah, rupiahNumber, sumRupiah } from "~/lib/rupiah";
import type { ExportTable } from "~/lib/spreadsheet";

import type { ClassSavings, Handover } from "./class-savings-repository";

export const monthLabel = (date: string, year = true) =>
  new Intl.DateTimeFormat(getLocale(), {
    month: "long",
    year: year ? "numeric" : undefined,
    timeZone: "UTC",
  }).format(new Date(date));
export function dayLabel(date: string, short = false) {
  const d = new Date(date);
  const weekday = new Intl.DateTimeFormat(getLocale(), {
    weekday: short ? "short" : "long",
    timeZone: "UTC",
  }).format(d);
  const day = new Intl.DateTimeFormat(getLocale(), {
    day: "numeric",
    month: short ? undefined : "short",
    timeZone: "UTC",
  }).format(d);
  return weekday + " " + day;
}
export const statusLabel = (h: Handover) => (h.posted ? m.cs_posted() : m.cs_pending());
export function historyTotals(history: readonly Pick<Handover, "amount" | "difference">[]) {
  const total = sumRupiah(history.map((h) => h.amount));
  const differences = history.filter((h) => h.difference > 0);
  const days = BigInt(history.length);
  return {
    total,
    average: days === 0n ? 0 : rupiahNumber((asRupiah(total) + days / 2n) / days),
    difference: sumRupiah(differences.map((h) => h.difference)),
    differenceCount: differences.length,
  };
}

export function historyTable(data: ClassSavings): ExportTable {
  return {
    header: [
      m.cs_unit(),
      m.cs_group(),
      m.cs_day(),
      m.cs_envelope(),
      m.cs_hour(),
      m.cs_count(),
      m.cs_status(),
      m.cs_amount(),
    ],
    rows: data.history.map((h) => [
      data.unitName,
      data.group,
      h.date,
      h.id,
      h.at,
      h.savers,
      statusLabel(h),
      h.amount,
    ]),
  };
}
export type Period = "week" | "month";
export function recapTable(data: ClassSavings, period: Period, individual: boolean): ExportTable {
  const date = data.history[0].date;
  // The demo snapshot ends on Monday, the first school day of this week.
  const scope = [data.unitName, data.group, period === "week" ? date : monthLabel(date)];
  const header = [m.cs_unit(), m.cs_group(), m.cs_period()];
  const deposits = data.students.map((s) => (period === "week" ? s.amount : s.monthDeposits));
  const total = sumRupiah(deposits);
  if (!individual) {
    const savers = deposits.filter((n) => n > 0).length;
    return {
      header: [...header, m.cs_amount(), m.cs_count(), m.cs_rate()],
      rows: [[...scope, total, savers, Math.round((savers * 100) / data.students.length) + "%"]],
    };
  }
  return {
    header: [...header, m.cs_student(), m.cs_balance(), m.nav_usage(), m.cs_amount()],
    rows: [
      ...data.students.map((s, i) => [...scope, s.name, s.balance, s.usage[period], deposits[i]!]),
      [
        ...scope,
        m.cs_sum(),
        sumRupiah(data.students.map((s) => s.balance)),
        sumRupiah(data.students.map((s) => s.usage[period])),
        total,
      ],
    ],
  };
}
