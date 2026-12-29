import {
  createYearRollover,
  decideYearRollover,
  getYearRollover,
  listClassGroups,
  listGradeLevels,
  listSchoolYears,
  listYearRollovers,
  listYearRolloverStudents,
  lockYearRollover,
  returnYearRollover,
  submitYearRollover,
  type DecideYearRolloverRequest,
  type LockYearRolloverRequest,
  type YearRollover,
} from "@cendekia/api-client/roster";

import { allPages } from "~/api/all-pages";
import { atVersion } from "~/api/unit-requests";

const scope = (unit: string) => ({ cache: "no-store" as const, headers: { "X-Unit-ID": unit } });

/** The body of a saved or read plan, or an error when the server answered with anything else. */
function ok<R extends { status: number; data: unknown }>(
  name: string,
  result: R,
): Extract<R, { status: 200 | 201 }>["data"] {
  if (result.status !== 200 && result.status !== 201) throw new Error(name);
  return result.data;
}

export const rolloverApi = {
  async overview(unit: string) {
    const [years, plans] = await Promise.all([
      allPages(async (cursor) => {
        const result = await listSchoolYears({ cursor, limit: 100 }, scope(unit));
        if (result.status !== 200) throw new Error("listSchoolYears");
        return result.data;
      }),
      listYearRollovers(scope(unit)),
    ]);
    if (plans.status !== 200) throw new Error("listYearRollovers");
    return { years, plans: plans.data.items };
  },
  plan: async (unit: string, id: string) =>
    ok("getYearRollover", await getYearRollover(id, scope(unit))),
  /** Every pupil of one class, or every pupil without one. */
  students: (unit: string, id: string, classId: string | undefined) =>
    allPages(async (cursor) => {
      const result = await listYearRolloverStudents(
        id,
        classId
          ? { sourceClassGroupId: classId, cursor, limit: 100 }
          : { unplaced: true, cursor, limit: 100 },
        scope(unit),
      );
      if (result.status !== 200) throw new Error("listYearRolloverStudents");
      return result.data;
    }),
  async targets(unit: string, schoolYearId: string) {
    const [groups, grades] = await Promise.all([
      allPages(async (cursor) => {
        const result = await listClassGroups({ schoolYearId, cursor, limit: 100 }, scope(unit));
        if (result.status !== 200) throw new Error("listClassGroups");
        return result.data;
      }),
      allPages(async (cursor) => {
        const result = await listGradeLevels({ cursor, limit: 100 }, scope(unit));
        if (result.status !== 200) throw new Error("listGradeLevels");
        return result.data;
      }),
    ]);
    return { groups, grades };
  },
  start: async (unit: string, sourceYearId: string, key: string) =>
    ok(
      "createYearRollover",
      await createYearRollover(
        { sourceYearId },
        { headers: { "X-Unit-ID": unit, "Idempotency-Key": key } },
      ),
    ),
  decide: async (unit: string, plan: YearRollover, body: DecideYearRolloverRequest) =>
    ok(
      "decideYearRollover",
      await decideYearRollover(plan.id, body, atVersion(unit, plan.version)),
    ),
  submit: async (unit: string, plan: YearRollover) =>
    ok("submitYearRollover", await submitYearRollover(plan.id, atVersion(unit, plan.version))),
  giveBack: async (unit: string, plan: YearRollover) =>
    ok("returnYearRollover", await returnYearRollover(plan.id, atVersion(unit, plan.version))),
  open: async (unit: string, plan: YearRollover, body: LockYearRolloverRequest) =>
    ok("lockYearRollover", await lockYearRollover(plan.id, body, atVersion(unit, plan.version))),
};
