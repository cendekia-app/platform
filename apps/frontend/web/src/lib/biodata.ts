import type { BiodataField, BiodataPart } from "@cendekia/api-client/people";
import { formatDate } from "@cendekia/i18n";
import { getLocale } from "@cendekia/i18n/runtime";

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
export const answered = ({ fields, answers }: Pick<BiodataPart, "fields" | "answers">) =>
  fields.flatMap((field) => {
    const answer = answers.find(({ key }) => key === field.key);
    return answer
      ? [{ key: field.key, label: labelOf(field), value: answerText(field, answer.value) }]
      : [];
  });
