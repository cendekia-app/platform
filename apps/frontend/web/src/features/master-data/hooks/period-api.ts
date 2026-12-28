import {
  activateSchoolYear,
  archiveGradeLevel,
  createGradeLevel,
  createSchoolYear,
  listGradeLevels,
  listSchoolYears,
  seedGradeLevels,
  updateGradeLevel,
  updateSchoolYear,
  updateSemester,
} from "@cendekia/api-client/roster";

import type { PeriodRepository } from "../model/period-repository";

async function all<T>(load: (cursor?: string) => Promise<{ items: T[]; nextCursor?: string }>) {
  const items: T[] = [];
  async function next(cursor?: string): Promise<T[]> {
    const page = await load(cursor);
    items.push(...page.items);
    return page.nextCursor ? next(page.nextCursor) : items;
  }
  return next();
}

export const periodApi: PeriodRepository = {
  async read(unit, withGrades) {
    const options = { headers: { "X-Unit-ID": unit } };
    const [years, grades] = await Promise.all([
      all(async (cursor) => {
        const result = await listSchoolYears({ cursor, limit: 200 }, options);
        if (result.status !== 200) throw new Error("listSchoolYears");
        return result.data;
      }),
      withGrades
        ? all(async (cursor) => {
            const result = await listGradeLevels(
              { cursor, limit: 200, includeArchived: true },
              options,
            );
            if (result.status !== 200) throw new Error("listGradeLevels");
            return result.data;
          })
        : [],
    ]);
    return { years, grades };
  },
  async save(unit, c) {
    const headers: Record<string, string> = { "X-Unit-ID": unit };
    if ("key" in c) headers["Idempotency-Key"] = c.key;
    else headers["If-Match"] = '"' + c.row.version + '"';
    const options = { headers };
    switch (c.kind) {
      case "seed":
        await seedGradeLevels(options);
        return;
      case "year":
        await createSchoolYear(c.body, options);
        return;
      case "grade":
        await createGradeLevel(c.body, options);
        return;
      case "editYear":
        await updateSchoolYear(c.row.id, c.body, options);
        return;
      case "semester":
        await updateSemester(c.row.id, c.body, options);
        return;
      case "editGrade":
        await updateGradeLevel(c.row.id, c.body, options);
        return;
      case "activate":
        await activateSchoolYear(c.row.id, options);
        return;
      case "archive":
        await archiveGradeLevel(c.row.id, options);
        return;
    }
  },
};
