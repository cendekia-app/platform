import type { BiodataAnswer, BiodataField } from "@cendekia/api-client/people";
import { phoneNumber } from "@cendekia/core/identity";
import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { getLocale } from "@cendekia/i18n/runtime";

/** One part of a form the server describes, with what was filled in: biodata of a pupil or a form of an applicant. */
export type AnswerPart = {
  key: string;
  label: string;
  labelEn: string;
  sensitive: boolean;
  fields: (BiodataField & { required?: boolean; hint?: string })[];
  answers: BiodataAnswer[];
  /** The guardian agrees to the use of this part apart from the form. */
  needsAgreement?: boolean;
  agreed?: boolean;
};

export const labelOf = ({ label, labelEn }: { label: string; labelEn: string }) =>
  getLocale() === "en" ? labelEn : label;

/** An answer as a person reads it. */
function answerText(field: BiodataField, value: string) {
  if (field.kind === "choice") {
    const choice = field.choices.find(({ key }) => key === value);
    return choice ? labelOf(choice) : value;
  }
  return field.kind === "date" ? formatDate(new Date(value)) : value;
}

/** The answers in the order of the form, each with its question. */
export const answered = ({ fields, answers }: Pick<AnswerPart, "fields" | "answers">) =>
  fields.flatMap((field) => {
    const answer = answers.find(({ key }) => key === field.key);
    return answer
      ? [{ key: field.key, label: labelOf(field), value: answerText(field, answer.value) }]
      : [];
  });

/** How far a part is filled in. */
export function progress({ fields, answers }: Pick<AnswerPart, "fields" | "answers">) {
  if (!answers.length) return m.bio_empty();
  return answers.length === fields.length
    ? m.bio_full()
    : m.bio_filled({ count: answers.length, total: fields.length });
}

/** Why the school asks a part that needs the agreement of the guardian. */
export const agreementOf = (part: string) =>
  part === "support" ? m.adm_agree_support() : m.adm_agree_health();

/** Select keeps "" for itself, so an answer taken back has a value of its own. */
export const noAnswer = "-";

/** What the form holds for each field; a field without an answer is left out. */
export const formAnswers = (fields: readonly BiodataField[], form: FormData): BiodataAnswer[] =>
  fields.flatMap(({ key, kind }) => {
    const typed = form.get(key);
    const value = typeof typed === "string" ? typed.trim() : "";
    if (!value || value === noAnswer) return [];
    return [{ key, value: kind === "phone" ? phoneNumber(value) : value }];
  });

/** Whether the guardian ticked the agreement of the part. */
export const formAgreed = (form: FormData) => form.has("agreed");
