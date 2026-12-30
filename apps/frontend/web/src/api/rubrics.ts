import { listRubrics, type Rubric } from "@cendekia/api-client/grading";

import { readAll } from "./savings-accounts";
import { json } from "./unit-requests";

export const rubricKeys = (unit: string) => ["grading", unit, "rubrics"] as const;

/** Every rubric of the school, retired ones included. */
export const rubricsQuery = (unit: string) => ({
  queryKey: rubricKeys(unit),
  queryFn: () => readAll<Rubric>((page) => listRubrics({ limit: 200, ...page }, json(unit))),
});
