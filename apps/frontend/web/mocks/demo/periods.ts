import { ApiError } from "@cendekia/api-client";
import { m } from "@cendekia/i18n/messages";

import type { CalendarData, PeriodRepository } from "~/features/master-data";

export function demoPeriods(
  defaults: (id: string) => string[],
  id: () => string,
  used: (unit: string, code: string) => boolean,
): PeriodRepository {
  const units = new Map<string, CalendarData>();
  function get(unit: string) {
    const data = units.get(unit) ?? { years: [], grades: [] };
    units.set(unit, data);
    return data;
  }
  return {
    async read(unit, withGrades) {
      const { years, grades } = get(unit);
      return structuredClone({ years, grades: withGrades ? grades : [] });
    },
    async save(unit, c) {
      const { years, grades } = get(unit);
      switch (c.kind) {
        case "year": {
          const schoolYearId = id();
          const b = c.body;
          if (years.some((y) => y.startsOn <= b.endsOn && b.startsOn <= y.endsOn))
            throw new ApiError(422, m.period_overlap(), undefined, "school-year-overlap");
          years.push({
            ...b,
            id: schoolYearId,
            version: 1,
            status: "planned",
            semesters: b.semesters.map((s) => ({
              startsOn: s.startsOn,
              endsOn: s.endsOn,
              number: s.number,
              id: id(),
              version: 1,
              schoolYearId,
            })),
          });
          break;
        }
        case "seed": {
          const names = defaults(unit);
          if (!names.length || grades.length) throw new ApiError(409, m.period_invalid());
          grades.push(
            ...names.map((name, index) => ({
              name,
              position: index + 1,
              id: id(),
              code: name.toLowerCase(),
              version: 1,
              archived: false,
            })),
          );
          break;
        }
        case "grade":
          if (grades.some((g) => g.code === c.body.code))
            throw new ApiError(409, m.period_invalid());
          grades.push({ ...c.body, id: id(), version: 1, archived: false });
          break;
        default: {
          if (c.kind === "archive" && used(unit, c.row.code))
            throw new ApiError(409, m.period_used(), undefined, "grade-level-in-use");
          const rows = [...years, ...grades, ...years.flatMap((y) => y.semesters)];
          const row = rows.find((r) => r.id === c.row.id);
          if (!row || row.version !== c.row.version) throw new ApiError(412, m.period_stale());
          Object.assign(
            row,
            "body" in c
              ? c.body
              : c.kind === "activate"
                ? { status: "active" }
                : { archived: true },
          );
          row.version++;
        }
      }
      grades.sort((a, b) => a.position - b.position);
    },
  };
}
