import type { SignupUnit } from "@cendekia/api-client/billing";
import type { UnitSummary } from "@cendekia/api-client/org";

type Numbers = Pick<SignupUnit, "npsn" | "nsm">;

/** The school that already carries one of these official numbers; both are unique in the whole country. */
export function sameSchool(asked: Numbers, units: UnitSummary[]): UnitSummary | undefined {
  return units.find(
    (unit) => (asked.npsn && unit.npsn === asked.npsn) || (asked.nsm && unit.nsm === asked.nsm),
  );
}

export const studentsOf = (units: Pick<SignupUnit, "students">[]) =>
  units.reduce((sum, unit) => sum + unit.students, 0);
