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

const scope = (unit: string) => ({ cache: "no-store" as const, headers: { "X-Unit-ID": unit } });
const at = (unit: string, plan: YearRollover) => ({
  headers: { "X-Unit-ID": unit, "If-Match": `"${plan.version}"` },
});

function ok<T>(name: string, result: { status: number; data: unknown }): T {
  if (result.status !== 200 && result.status !== 201) throw new Error(name);
  return result.data as T;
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
    ok<YearRollover>("getYearRollover", await getYearRollover(id, scope(unit))),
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
    ok<YearRollover>(
      "createYearRollover",
      await createYearRollover(
        { sourceYearId },
        { headers: { "X-Unit-ID": unit, "Idempotency-Key": key } },
      ),
    ),
  decide: async (unit: string, plan: YearRollover, body: DecideYearRolloverRequest) =>
    ok<YearRollover>("decideYearRollover", await decideYearRollover(plan.id, body, at(unit, plan))),
  submit: async (unit: string, plan: YearRollover) =>
    ok<YearRollover>("submitYearRollover", await submitYearRollover(plan.id, at(unit, plan))),
  giveBack: async (unit: string, plan: YearRollover) =>
    ok<YearRollover>("returnYearRollover", await returnYearRollover(plan.id, at(unit, plan))),
  open: async (unit: string, plan: YearRollover, body: LockYearRolloverRequest) =>
    ok<YearRollover>("lockYearRollover", await lockYearRollover(plan.id, body, at(unit, plan))),
};
