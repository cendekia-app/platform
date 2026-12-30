import type { EmployeeSummary, StaffChartRow } from "@cendekia/api-client/hr";
import { m } from "@cendekia/i18n/messages";

export const credentialLabel = {
  superior: m.hr_superior,
  health: m.hr_health,
  employment: m.hr_employment_bpjs,
};

export function degreeGap({ positions, employment }: EmployeeSummary) {
  if (!positions.includes("teacher") || employment?.certified) return undefined;
  if (!employment?.education) return m.hr_missing_degree();
  if (employment.education === "sma" || employment.education === "diploma")
    return m.hr_verify_degree();
  return undefined;
}

export type StaffBranch = { person: StaffChartRow; reports: StaffBranch[] };

export function hierarchy(items: readonly StaffChartRow[]) {
  const nodes = new Map<string, StaffBranch>();
  for (const person of items) nodes.set(person.staffId, { person, reports: [] });
  const roots: StaffBranch[] = [];
  for (const node of nodes.values()) {
    const parent = node.person.superiorId && nodes.get(node.person.superiorId);
    if (parent) parent.reports.push(node);
    else roots.push(node);
  }
  return {
    teams: roots.filter((node) => node.reports.length > 0),
    unassigned: roots.filter((node) => node.reports.length === 0),
  };
}
