import type { BiodataField } from "@cendekia/api-client/people";
import { m } from "@cendekia/i18n/messages";

import type { CustomField, CustomFieldCreate, CustomFieldUpdate } from "./settings-repository";

export type FieldType = CustomField["type"];
/** One choice while it is typed. A choice that is already stored has its value and can only change its label. */
export type Choice = { id: string; value?: string; label: string };
export type Draft = {
  label: string;
  hint: string;
  type: FieldType;
  required: boolean;
  choices: readonly Choice[];
};

export const typeText: Record<FieldType, () => string> = {
  text: m.custom_type_text,
  integer: m.custom_type_integer,
  date: m.custom_type_date,
  choice: m.custom_type_choice,
  boolean: m.custom_type_boolean,
};

/** A code from the name, so nobody has to think of one. The server never frees a code, so a taken one gets a number. */
export function codeOf(label: string, taken: readonly string[]): string {
  const plain = label
    .normalize("NFD")
    .toLowerCase()
    .replaceAll(/\p{M}/gu, "")
    .replaceAll(/[^a-z0-9]+/g, "_")
    .replaceAll(/^[_0-9]+|_+$/g, "")
    .slice(0, 34);
  const base = plain.length > 1 ? plain : "kolom";
  let code = base;
  for (let n = 2; taken.includes(code); n += 1) code = `${base}_${n}`;
  return code;
}

/** Choices with a name, each with a value of its own. */
export function optionsOf(choices: readonly Choice[]) {
  const named = choices.filter(({ label }) => label.trim());
  const used = named.flatMap(({ value }) => (value ? [value] : []));
  return named.map(({ value, label }) => {
    const own = value ?? optionValue(label, used);
    used.push(own);
    return { value: own, label: label.trim() };
  });
}

/** A choice may start with a digit, as sizes and years do. */
function optionValue(label: string, used: readonly string[]) {
  const plain = label
    .toLowerCase()
    .replaceAll(/[^a-z0-9]+/g, "_")
    .replaceAll(/^_+|_+$/g, "")
    .slice(0, 34);
  const base = plain || "pilihan";
  let own = base;
  for (let n = 2; used.includes(own); n += 1) own = `${base}_${n}`;
  return own;
}

export const draftOf = (field?: CustomField): Draft => ({
  label: field?.label ?? "",
  hint: field?.description ?? "",
  type: field?.type ?? "text",
  required: field?.required ?? false,
  choices: field?.options?.map((option) => ({ ...option, id: option.value })) ?? [],
});

export function newField(
  entity: CustomField["entity"],
  draft: Draft,
  existing: readonly CustomField[],
): CustomFieldCreate {
  return {
    entity,
    key: codeOf(
      draft.label,
      existing.map(({ key }) => key),
    ),
    label: draft.label.trim(),
    ...(draft.hint.trim() && { description: draft.hint.trim() }),
    type: draft.type,
    required: draft.required,
    ...(draft.type === "choice" && { options: optionsOf(draft.choices) }),
    position: Math.min(1000, Math.max(-1, ...existing.map(({ position }) => position)) + 1),
  };
}

export const editedField = (draft: Draft): CustomFieldUpdate => ({
  label: draft.label.trim(),
  description: draft.hint.trim(),
  required: draft.required,
  ...(draft.type === "choice" && { options: optionsOf(draft.choices) }),
});

const kinds = {
  text: "line",
  integer: "number",
  date: "date",
  choice: "choice",
  boolean: "choice",
} as const;

/** The field as the form of a record asks it. */
export function question(
  draft: Draft,
  key = "preview",
): BiodataField & { required: boolean; hint?: string } {
  const label = draft.label.trim() || m.custom_label();
  const choices =
    draft.type === "boolean"
      ? [
          { value: "yes", label: m.console_yes() },
          { value: "no", label: m.console_no() },
        ]
      : optionsOf(draft.choices);
  return {
    key,
    kind: kinds[draft.type],
    label,
    labelEn: label,
    choices: choices.map((one) => ({ key: one.value, label: one.label, labelEn: one.label })),
    min: 0,
    max: draft.type === "integer" ? 999_999_999 : 100,
    required: draft.required,
    ...(draft.hint.trim() && { hint: draft.hint.trim() }),
  };
}
