import type { ReportCardTerm } from "~/features/dashboards/model/dashboard-repository";

export type DemoReportCardSnapshot = { term: ReportCardTerm };

/** The prototype's sample odd-term readiness batch, independent of the attendance read. */
export const demoReportCardSnapshot: DemoReportCardSnapshot = {
  term: { schoolYear: "2026/2027", semester: 1 },
};
