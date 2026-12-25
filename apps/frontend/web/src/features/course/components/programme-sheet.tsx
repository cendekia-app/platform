import type { CourseProgramme } from "@cendekia/api-client/course";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Select } from "@cendekia/ui/components/select";
import { PlusIcon, TrashIcon } from "@phosphor-icons/react";
import { useState } from "react";

import { Check } from "~/components/forms/check";
import { FormDialog } from "~/components/forms/form-sheet";
import { programmeKinds } from "~/lib/course";
import { formText } from "~/lib/form-text";

import { courseApi } from "../hooks/course-api";
import {
  materialRows,
  type MaterialRow,
  materialsOf,
  mostMaterials,
  newMaterial,
  wholeNumber,
} from "../model/forms";

type Kind = CourseProgramme["kind"];
const kinds = Object.entries(programmeKinds).map(([value, label]) => ({ value, label: label() }));

/** What the national curriculum gives each phase, local content included (Permendikdasmen 13/2025, annex II). */
const loads: Partial<Record<Kind, () => string>> = {
  paket_a: m.crs_load_paket_a,
  paket_b: m.crs_load_paket_b,
  paket_c: m.crs_load_paket_c,
};

/** Makes a programme or changes one; its kind stays, because certificates and credits follow it. */
export function ProgrammeSheet({
  unit,
  programme,
  onSaved,
  onClose,
}: {
  unit: string;
  programme?: CourseProgramme;
  onSaved: () => void;
  onClose: () => void;
}) {
  const [materials, setMaterials] = useState(() => materialRows(programme));
  const [kind, setKind] = useState(programme?.kind);
  const [archived, archive] = useState(programme?.archived ?? false);
  const title = programme ? m.crs_programme_change() : m.crs_programme_new();
  return (
    <FormDialog
      title={title}
      submit={m.crs_programme_save()}
      send={(_, form) =>
        courseApi.saveProgramme(
          unit,
          {
            name: formText(form, "name"),
            kind: programme?.kind ?? (formText(form, "kind") as Kind),
            pass: wholeNumber(form, "pass"),
            share: wholeNumber(form, "share"),
            ...(formText(form, "credits") && { credits: wholeNumber(form, "credits") }),
            archived,
            materials: materialsOf(materials),
          },
          programme,
        )
      }
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <Field label={m.crs_programme_name()} error={errors.name}>
            <Input
              name="name"
              required
              maxLength={120}
              pattern=".*\S.*"
              placeholder={m.crs_programme_name_example()}
              defaultValue={programme?.name}
            />
          </Field>
          {!programme && (
            <Field label={m.crs_kind()} error={errors.kind}>
              <Select
                name="kind"
                required
                placeholder={m.crs_kind_pick()}
                options={kinds}
                onValueChange={(next) => {
                  setKind(next as Kind);
                  changed();
                }}
              />
            </Field>
          )}
          <div className="grid items-start gap-5 sm:grid-cols-2">
            <Field label={m.crs_pass()} error={errors.pass}>
              <Input
                name="pass"
                type="number"
                inputMode="numeric"
                required
                min={0}
                max={100}
                title={m.thf_exam_mark_invalid()}
                defaultValue={programme?.pass ?? 70}
              />
            </Field>
            <Field label={m.crs_share_percent()} error={errors.share}>
              <Input
                name="share"
                type="number"
                inputMode="numeric"
                required
                min={0}
                max={100}
                title={m.thf_exam_mark_invalid()}
                defaultValue={programme?.share ?? 80}
              />
            </Field>
          </div>
          {kind && <LoadField kind={kind} value={programme?.credits} error={errors.credits} />}
          <Materials
            rows={materials}
            onChange={(next) => {
              setMaterials(next);
              changed();
            }}
          />
          {programme && (
            <Check
              label={m.crs_archive()}
              checked={archived}
              onChange={(on) => {
                archive(on);
                changed();
              }}
            />
          )}
        </>
      )}
    </FormDialog>
  );
}

/** Only Paket A, B and C count their load in credits. */
function LoadField({
  kind,
  value,
  error,
}: {
  kind: Kind;
  value: number | undefined;
  error: string | undefined;
}) {
  const hint = loads[kind];
  if (!hint) return null;
  return (
    <Field label={m.crs_load()} hint={hint()} error={error}>
      <Input
        name="credits"
        type="number"
        inputMode="numeric"
        min={1}
        max={999}
        title={m.crs_load_invalid()}
        className="w-28"
        defaultValue={value}
      />
    </Field>
  );
}

/** What is taught and scored, one line each. */
function Materials({
  rows,
  onChange,
}: {
  rows: readonly MaterialRow[];
  onChange: (rows: MaterialRow[]) => void;
}) {
  return (
    <fieldset className="flex min-w-0 flex-col gap-2">
      <legend className="mb-1.5 text-sm font-medium">{m.crs_materials()}</legend>
      <p className="text-sm text-muted-foreground">{m.crs_materials_hint()}</p>
      {rows.map(({ key, name }, index) => (
        <div key={key} className="flex items-center gap-2">
          <Input
            aria-label={m.crs_material_number({ number: String(index + 1) })}
            required={rows.length === 1}
            name={rows.length === 1 ? "material" : undefined}
            maxLength={120}
            placeholder={m.crs_material_example()}
            value={name}
            onChange={(event) =>
              onChange(
                rows.map((row) => (row.key === key ? { ...row, name: event.target.value } : row)),
              )
            }
          />
          {rows.length > 1 && (
            <Button
              variant="ghost"
              size="icon"
              aria-label={m.crs_material_remove({ number: String(index + 1) })}
              onClick={() => onChange(rows.filter((row) => row.key !== key))}
            >
              <TrashIcon aria-hidden />
            </Button>
          )}
        </div>
      ))}
      {rows.length < mostMaterials && (
        <Button
          className="self-start pointer-coarse:min-h-11"
          onClick={() => onChange([...rows, newMaterial()])}
        >
          <PlusIcon aria-hidden />
          {m.crs_material_add()}
        </Button>
      )}
    </fieldset>
  );
}
