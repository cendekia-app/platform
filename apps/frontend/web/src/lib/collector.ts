import type { PermitDays } from "@cendekia/api-client/preschool";
import { m } from "@cendekia/i18n/messages";

import { formText } from "./form-text";

type Relation = PermitDays["relationship"];

/** Who a guardian may let collect a child. */
export const collectorRelations: Record<Relation, () => string> = {
  grandparent: m.collector_grandparent,
  sibling: m.collector_sibling,
  relative: m.collector_relative,
  caregiver: m.collector_caregiver,
  driver: m.collector_driver,
  neighbour: m.collector_neighbour,
  other: m.family_other,
};

const names: Partial<Record<string, () => string>> = {
  ...collectorRelations,
  mother: m.family_mother,
  father: m.family_father,
  guardian: m.family_guardian,
};

/** What a guardian or a collector is to the child. */
export const relationName = (relationship: string) => (names[relationship] ?? m.family_other)();

/** The permit a form describes; without days of its own it holds for today. */
export function permitOf(form: FormData, today: string): PermitDays {
  const asked = formText(form, "relationship");
  const relationship = (Object.keys(collectorRelations) as Relation[]).find((key) => key === asked);
  return {
    name: formText(form, "name"),
    relationship: relationship ?? "other",
    firstDay: formText(form, "firstDay") || today,
    lastDay: formText(form, "lastDay") || today,
  };
}
