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

export function hierarchy(items: StaffChartRow[]) {
  const children = new Map<string | undefined, StaffChartRow[]>();
  for (const row of items) {
    const group = children.get(row.superiorId) ?? [];
    group.push(row);
    children.set(row.superiorId, group);
  }
  const out: { person: StaffChartRow; depth: number; superior?: string }[] = [];
  function visit(depth: number, parent?: StaffChartRow) {
    for (const person of children.get(parent?.staffId) ?? []) {
      out.push({ person, depth, ...(parent ? { superior: parent.name } : {}) });
      visit(depth + 1, person);
    }
  }
  visit(0);
  return out;
}
