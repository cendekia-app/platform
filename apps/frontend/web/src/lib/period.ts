import { schoolYearOf } from "@cendekia/core/academic";
export type Period = { from: string; to: string };
export function validPeriod({ from, to }: Period, today: string) {
  const days = (Date.parse(to) - Date.parse(from)) / 86400000;
  return from.length === 10 && to.length === 10 && days >= 0 && days < 366 && to <= today;
}

export type PeriodPreset = "month" | "last_month" | "school_year";

const iso = (day: Date) => day.toISOString().slice(0, 10);

/** The dates behind a named period, up to today. A school year starts on 1 July. */
export function presetPeriod(preset: PeriodPreset, today: string): Period {
  const year = Number(today.slice(0, 4));
  const month = Number(today.slice(5, 7));
  if (preset === "month") return { from: `${today.slice(0, 8)}01`, to: today };
  if (preset === "school_year")
    return { from: `${schoolYearOf(new Date(year, month - 1, 1)).start}-07-01`, to: today };
  return {
    from: iso(new Date(Date.UTC(year, month - 2, 1))),
    to: iso(new Date(Date.UTC(year, month - 1, 0))),
  };
}
