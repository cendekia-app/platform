import type { Application } from "@cendekia/api-client/admission";
import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";

import { relationships } from "./form";

type Family = Pick<Application, "child" | "guardian">;

/** The child and the guardian as label and value. Empty once the details were erased. */
export function familyFacts({ child, guardian }: Family) {
  const facts: { label: string; value: string }[] = [];
  if (child) {
    facts.push(
      {
        label: m.staff_gender(),
        value: child.gender === "male" ? m.staff_male() : m.staff_female(),
      },
      {
        label: m.pupil_birthday(),
        value: [child.birthPlace, formatDate(child.birthDate)].filter(Boolean).join(", "),
      },
    );
    if (child.previousSchool)
      facts.push({ label: m.adm_previous_school(), value: child.previousSchool });
    if (child.nisn) facts.push({ label: m.pupil_nisn(), value: child.nisn });
  }
  if (guardian)
    facts.push(
      {
        label: m.adm_guardian(),
        value: m.adm_guardian_as({
          name: guardian.name,
          relationship: relationships[guardian.relationship]().toLowerCase(),
        }),
      },
      { label: m.family_phone(), value: guardian.phone },
    );
  return facts;
}
