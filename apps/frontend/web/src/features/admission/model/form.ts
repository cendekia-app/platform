import type {
  Application,
  ApplicationForm,
  Intake,
  IntakeDocumentsItem,
} from "@cendekia/api-client/admission";
import { m } from "@cendekia/i18n/messages";
import { isDate, typedDate } from "@cendekia/ui/lib/calendar";

import { FormError } from "~/api/errors";
import { phoneNumber } from "~/lib/phone";

export function text(form: FormData, key: string): string {
  const value = form.get(key);
  return typeof value === "string" ? value.trim() : "";
}

const genders = ["female", "male"] as const;
export const relationships: Record<
  NonNullable<Application["guardian"]>["relationship"],
  () => string
> = {
  mother: m.family_mother,
  father: m.family_father,
  guardian: m.family_guardian,
  other: m.family_other,
};

/** What the operator wrote down, as the server takes it. A mistake is named before anything is sent. */
export function applicationForm(
  form: FormData,
  seen: IntakeDocumentsItem[],
  wave: Pick<Intake, "order">,
): ApplicationForm {
  const gender = genders.find((key) => key === text(form, "gender"));
  const relationship = (Object.keys(relationships) as (keyof typeof relationships)[]).find(
    (key) => key === text(form, "relationship"),
  );
  const birthDate = typedDate(text(form, "birthDate"));
  const phone = phoneNumber(text(form, "phone"));
  if (!gender) throw new FormError(m.pupil_bad_gender());
  if (!isDate(birthDate)) throw new FormError(m.pupil_bad_birth());
  if (!relationship) throw new FormError(m.adm_bad_relationship());
  if (!/^\+62[1-9]\d{7,11}$/.test(phone)) throw new FormError(m.adm_bad_phone());
  const typed = text(form, "score").replace(",", ".");
  const score = wave.order === "score" && typed ? Number(typed) : undefined;
  if (score !== undefined && !(score >= 0 && score <= 100)) throw new FormError(m.adm_bad_score());
  const birthPlace = text(form, "birthPlace");
  const nisn = text(form, "nisn");
  const previousSchool = text(form, "previousSchool");
  return {
    child: {
      name: text(form, "name"),
      gender,
      birthDate,
      ...(birthPlace ? { birthPlace } : {}),
      ...(nisn ? { nisn } : {}),
      ...(previousSchool ? { previousSchool } : {}),
    },
    guardian: { name: text(form, "guardianName"), relationship, phone },
    documentsSeen: seen,
    ...(score === undefined ? {} : { score }),
  };
}
