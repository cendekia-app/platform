import type { BiodataAnswer, BiodataField, BiodataPart } from "@cendekia/api-client/people";
import { m } from "@cendekia/i18n/messages";

import { phoneNumber } from "~/lib/phone";

/** The person may write the ordinary parts, and open or write the sensitive ones. */
export type BiodataAccess = { edit: boolean; sensitive: boolean; editSensitive: boolean };

/** Select keeps "" for itself, so an answer taken back has a value of its own. */
export const noAnswer = "-";

/** How far a part is filled in. */
export function progress({ fields, answers }: Pick<BiodataPart, "fields" | "answers">) {
  if (!answers.length) return m.bio_empty();
  return answers.length === fields.length
    ? m.bio_full()
    : m.bio_filled({ count: answers.length, total: fields.length });
}

/** What the form holds for each field; a field without an answer is left out. */
export const formAnswers = (fields: readonly BiodataField[], form: FormData): BiodataAnswer[] =>
  fields.flatMap(({ key, kind }) => {
    const typed = form.get(key);
    const value = typeof typed === "string" ? typed.trim() : "";
    if (!value || value === noAnswer) return [];
    return [{ key, value: kind === "phone" ? phoneNumber(value) : value }];
  });
