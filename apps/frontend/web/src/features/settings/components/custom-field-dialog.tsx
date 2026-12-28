import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Checkbox } from "@cendekia/ui/components/checkbox";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Notice } from "@cendekia/ui/components/notice";
import { Select } from "@cendekia/ui/components/select";
import { ArchiveIcon, PlusIcon, XIcon } from "@phosphor-icons/react";
import { useState } from "react";

import { FormError } from "~/api/errors";
import { AnswerFields } from "~/components/forms/answer-fields";
import { FormDialog } from "~/components/forms/form-sheet";

import {
  type Choice,
  type Draft,
  draftOf,
  editedField,
  type FieldType,
  newField,
  optionsOf,
  question,
  typeText,
} from "../model/custom-field";
import type { CustomField, SettingsRepository } from "../model/settings-repository";

const maxChoices = 50;
const types = (Object.keys(typeText) as FieldType[]).map((value) => ({
  value,
  label: typeText[value](),
}));
const blank = (): Choice => ({ id: crypto.randomUUID(), label: "" });

type Props = {
  entity: CustomField["entity"];
  /** Absent for a new field. */
  field: CustomField | undefined;
  existing: readonly CustomField[];
  unit: string;
  settings: SettingsRepository;
  onDone: (text: string) => void;
  onClose: () => void;
};

/** One field of the school, drawn below as the people who fill it in will see it (0010 UX-004). */
export function CustomFieldDialog(props: Props) {
  const { entity, field, existing, unit, settings, onDone, onClose } = props;
  const [draft, setDraft] = useState(() => draftOf(field));
  const [archiving, archive] = useState(false);
  const put = (change: Partial<Draft>) => setDraft((now) => ({ ...now, ...change }));
  if (field && archiving)
    return (
      <FormDialog
        title={m.custom_archive_title({ field: field.label })}
        description={m.custom_archive_hint()}
        submit={m.custom_archive()}
        send={() => settings.archiveField(unit, field)}
        onSaved={() => onDone(m.custom_archive_done({ field: field.label }))}
        onClose={() => archive(false)}
      >
        {() => null}
      </FormDialog>
    );
  const send = (key: string) => {
    if (draft.type === "choice" && optionsOf(draft.choices).length < 2)
      throw new FormError(m.custom_choices_few());
    return field
      ? settings.editField(unit, field, editedField(draft))
      : settings.addField(unit, newField(entity, draft, existing), key);
  };
  return (
    <FormDialog
      title={field ? m.custom_edit() : m.custom_add()}
      submit={m.custom_save()}
      send={send}
      onSaved={(saved) => onDone(m.custom_saved({ field: saved.label }))}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <Notice tone="warning" title={m.custom_warning()} />
          <Field label={m.custom_label()} error={errors["label"]}>
            <Input
              name="label"
              required
              maxLength={100}
              value={draft.label}
              onChange={(event) => put({ label: event.target.value })}
            />
          </Field>
          <Field label={m.custom_type()} hint={field && m.custom_type_fixed()}>
            <Select
              disabled={Boolean(field)}
              options={types}
              value={draft.type}
              onValueChange={(type) => {
                put({
                  type: type as FieldType,
                  choices: type === "choice" ? [blank(), blank()] : [],
                });
                changed();
              }}
            />
          </Field>
          {draft.type === "choice" && (
            <Choices
              choices={draft.choices}
              onChange={(choices) => {
                put({ choices });
                changed();
              }}
            />
          )}
          <Field label={m.custom_hint()} optional>
            <Input
              name="hint"
              maxLength={300}
              value={draft.hint}
              onChange={(event) => put({ hint: event.target.value })}
            />
          </Field>
          <label className="flex min-h-11 cursor-pointer items-center gap-2.5 text-sm">
            <Checkbox
              checked={draft.required}
              onCheckedChange={(on) => {
                put({ required: on === true });
                changed();
              }}
            />
            {m.custom_required_label()}
          </label>
          <Preview draft={draft} />
          {field && (
            <Button variant="ghost" className="self-start" onClick={() => archive(true)}>
              <ArchiveIcon aria-hidden />
              {m.custom_archive()}
            </Button>
          )}
        </>
      )}
    </FormDialog>
  );
}

/** The answers to pick. One that records may hold already keeps its place; only its name changes. */
function Choices({
  choices,
  onChange,
}: {
  choices: readonly Choice[];
  onChange: (choices: Choice[]) => void;
}) {
  return (
    <fieldset className="flex flex-col gap-2">
      <legend className="mb-1.5 text-sm font-medium">{m.custom_choices()}</legend>
      {choices.map((one, index) => (
        <div key={one.id} className="flex items-center gap-2">
          <Input
            aria-label={m.custom_choice_number({ number: index + 1 })}
            maxLength={100}
            value={one.label}
            onChange={(event) =>
              onChange(
                choices.map((other) =>
                  other.id === one.id ? { ...other, label: event.target.value } : other,
                ),
              )
            }
          />
          {!one.value && (
            <Button
              variant="ghost"
              size="icon"
              aria-label={m.custom_choice_remove({ number: index + 1 })}
              onClick={() => onChange(choices.filter((other) => other.id !== one.id))}
            >
              <XIcon aria-hidden />
            </Button>
          )}
        </div>
      ))}
      {choices.length < maxChoices && (
        <Button size="sm" className="self-start" onClick={() => onChange([...choices, blank()])}>
          <PlusIcon aria-hidden />
          {m.custom_choice_add()}
        </Button>
      )}
    </fieldset>
  );
}

function Preview({ draft }: { draft: Draft }) {
  const asked = question(draft);
  return (
    <section aria-label={m.custom_preview()} className="rounded-lg bg-subtle p-4">
      <p className="mb-3 text-sm text-muted-foreground">{m.custom_preview()}</p>
      {/* Nothing typed here is kept: it only shows how the field looks. */}
      <div inert>
        <AnswerFields
          key={JSON.stringify(asked)}
          part={{ key: "preview", fields: [asked], answers: [] }}
          errors={{}}
          changed={() => undefined}
        />
      </div>
    </section>
  );
}
