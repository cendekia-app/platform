import * as api from "@cendekia/api-client/meals";

import { readClasses } from "~/api/class-members";
import { json, ok } from "~/api/desk-requests";

type Command =
  | { kind: "revise"; body: api.MealPlan }
  | { kind: "cancel"; body: api.MealCancellation }
  | { kind: "receive"; body: api.MealReceipt }
  | { kind: "distribute"; body: api.MealHandoff }
  | { kind: "finish"; body: api.MealReturn };

const save = (request: Promise<{ status: number; data: unknown }>) => ok<api.MealSaved>(request);

export function meals(unit: string) {
  const read = { ...json(unit), cache: "no-store" as const };
  const write = (key: string, head?: api.MealService) => ({
    headers: {
      ...read.headers,
      "Idempotency-Key": key,
      ...(head ? { "If-Match": '"' + head.version + '"' } : {}),
    },
  });
  return {
    week: (day?: string) => ok<api.MealWeek>(api.listMealWeek(day ? { day } : undefined, read)),
    groups: async (today: string) =>
      (await readClasses(unit, today)).items.filter((g) => !g.archived),
    allergies: (id: string, group: string, signal: AbortSignal) =>
      ok<api.AllergyCheck>(api.readMealAllergies(id, group, { ...read, signal })),
    create: (key: string, body: api.MealPlan) => save(api.planMeal(body, write(key))),
    change: (s: api.MealService, key: string, c: Command) => {
      const opt = write(key, s);
      switch (c.kind) {
        case "revise":
          return save(api.reviseMeal(s.id, c.body, opt));
        case "cancel":
          return save(api.cancelMeal(s.id, c.body, opt));
        case "receive":
          return save(api.receiveMeal(s.id, c.body, opt));
        case "distribute":
          return save(api.distributeMeal(s.id, c.body, opt));
        default:
          return save(api.finishMeal(s.id, c.body, opt));
      }
    },
  };
}
