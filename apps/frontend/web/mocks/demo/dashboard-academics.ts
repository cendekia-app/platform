import type { ReportCardTerm } from "~/features/dashboards/model/dashboard-repository";

type Dates = { from: string; to: string };

export type DemoAcademicCalendar = {
  year: Dates & { name: string };
  semesters: readonly (Dates & { number: 1 | 2 })[];
};

export type DemoReportCardSnapshot = { term: ReportCardTerm };

/** Synthetic year from spec 0007 AC-001, not a default for real unit calendars. */
export const demoAcademicCalendar: DemoAcademicCalendar = {
  year: { name: "2026/2027", from: "2026-07-01", to: "2027-06-30" },
  semesters: [
    { number: 1, from: "2026-07-01", to: "2026-12-31" },
    { number: 2, from: "2027-01-01", to: "2027-06-30" },
  ],
};

/** The prototype's sample odd-term readiness batch, independent of the attendance read. */
export const demoReportCardSnapshot: DemoReportCardSnapshot = {
  term: { schoolYear: "2026/2027", semester: 1 },
};

/** Between dated semesters there is no current semester. The school year may still be open. */
export function academicRangesOn(calendar: DemoAcademicCalendar, day: string) {
  const includes = ({ from, to }: Dates) => from <= day && day <= to;
  if (!includes(calendar.year)) return {};
  return { year: calendar.year, semester: calendar.semesters.find(includes) };
}
