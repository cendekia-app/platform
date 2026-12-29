import {
  createUnit,
  updateUnitIdentity,
  type CreateUnitRequestLevel,
  type CreateUnitRequestTimeZone,
  type Institution,
  type UnitIdentifierCheck,
  type UnitSummary,
} from "@cendekia/api-client/org";
import { LEVELS, levelInfo, npsnPattern, nsmPattern } from "@cendekia/core/organization";
import { formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Notice } from "@cendekia/ui/components/notice";
import { Select } from "@cendekia/ui/components/select";
import { useState } from "react";

import { EvidenceField } from "~/components/evidence-field";
import { type FormErrors, FormDialog, text } from "~/components/form-dialog";
import { ChoiceField } from "~/components/record-fields";
import { matchOptions, writeOptions } from "~/lib/console-api";

import { needsCheck } from "../model/identifiers";

const zones: Record<CreateUnitRequestTimeZone, () => string> = {
  "Asia/Jakarta": m.console_zone_wib,
  "Asia/Makassar": m.console_zone_wita,
  "Asia/Jayapura": m.console_zone_wit,
};

/** What a school said about itself, to start the form with; its numbers are still looked up in the register. */
export type UnitDraft = Pick<UnitSummary, "name" | "level" | "npsn" | "nsm">;

/**
 * Adds a school or corrects its name and official numbers. A new or changed number needs a look in the official
 * register (0004 FR-027), so the check appears only when a number changed.
 */
export function UnitForm({
  institution,
  unit,
  draft,
  institutions,
  onClose,
}: {
  institution: string;
  unit?: UnitSummary;
  draft?: UnitDraft;
  /** Lets the person choose, starting with `institution`, when the foundation has more than one. */
  institutions?: Institution[];
  onClose: () => void;
}) {
  const start = unit ?? draft;
  const [npsn, setNpsn] = useState(start?.npsn ?? "");
  const [nsm, setNsm] = useState(start?.nsm ?? "");
  const [level, setLevel] = useState(start?.level ?? "");
  const numbered = level !== "office";
  const changed = numbered ? needsCheck({ npsn, nsm }, unit) : [];
  return (
    <FormDialog
      title={unit ? m.console_unit_edit() : m.console_unit_new()}
      onClose={onClose}
      send={(form, key) => {
        const checks = changed.map((namespace): UnitIdentifierCheck => ({
          namespace,
          checkedOn: text(form, "checkedOn") ?? "",
          registryUnitType: text(form, "registryUnitType") ?? "",
          evidenceRef: text(form, "evidenceRef") ?? "",
        }));
        const name = text(form, "name") ?? "";
        const identifierChecks = checks.length ? checks : undefined;
        if (unit)
          return updateUnitIdentity(
            unit.id,
            {
              name,
              npsn: npsn === (unit.npsn ?? "") ? undefined : npsn || null,
              nsm: nsm === (unit.nsm ?? "") ? undefined : nsm || null,
              identifierChecks,
            },
            matchOptions(unit.version),
          );
        const body = {
          institutionId: text(form, "institutionId") ?? institution,
          name,
          level: text(form, "level") as CreateUnitRequestLevel,
          timeZone: text(form, "timeZone") as CreateUnitRequestTimeZone,
          identifierChecks,
        };
        if (!numbered) return createUnit({ ...body, level: "office" }, writeOptions(key));
        return createUnit(
          npsn ? { ...body, npsn, nsm: nsm || undefined } : { ...body, nsm },
          writeOptions(key),
        );
      }}
    >
      {(errors) => (
        <>
          <Field label={m.console_unit_name()} error={errors.name}>
            <Input
              name="name"
              required
              maxLength={200}
              defaultValue={start?.name}
              placeholder={m.console_unit_example()}
            />
          </Field>
          {institutions && institutions.length > 1 && (
            <Field label={m.console_institution()} error={errors.institutionId}>
              <Select
                name="institutionId"
                required
                defaultValue={institution}
                options={institutions.map(({ id, name }) => ({ value: id, label: name }))}
              />
            </Field>
          )}
          {!unit && (
            <div className="grid items-start gap-4 sm:grid-cols-2">
              <Field label={m.console_unit_level()} error={errors.level}>
                <Select
                  name="level"
                  required
                  value={level}
                  onValueChange={setLevel}
                  placeholder={m.group_prompt()}
                  options={LEVELS.map((value) => ({ value, label: levelInfo(value).label }))}
                />
              </Field>
              <ChoiceField
                label={m.console_zone()}
                name="timeZone"
                words={zones}
                defaultValue="Asia/Jakarta"
                error={errors.timeZone}
              />
            </div>
          )}
          {numbered ? (
            <NumberFields npsn={npsn} nsm={nsm} onNpsn={setNpsn} onNsm={setNsm} errors={errors} />
          ) : (
            <Notice title={m.console_office_note()} />
          )}
          {changed.length > 0 && <RegisterCheck errors={errors} />}
        </>
      )}
    </FormDialog>
  );
}

/** The two official numbers; a school needs at least one. */
function NumberFields({
  npsn,
  nsm,
  onNpsn,
  onNsm,
  errors,
}: {
  npsn: string;
  nsm: string;
  onNpsn: (value: string) => void;
  onNsm: (value: string) => void;
  errors: FormErrors;
}) {
  return (
    <div className="grid items-start gap-4 sm:grid-cols-2">
      <Field label="NPSN" hint={m.console_npsn_hint()} error={errors.npsn}>
        <Input
          name="npsn"
          value={npsn}
          onChange={(event) => onNpsn(event.target.value.trim().toUpperCase())}
          required={!nsm}
          pattern={npsnPattern}
          title={m.console_npsn_hint()}
          className="tabular"
        />
      </Field>
      <Field label="NSM" hint={m.console_nsm_hint()} error={errors.nsm}>
        <Input
          name="nsm"
          value={nsm}
          onChange={(event) => onNsm(event.target.value.trim())}
          required={!npsn}
          inputMode="numeric"
          pattern={nsmPattern}
          title={m.console_nsm_hint()}
          className="tabular"
        />
      </Field>
    </div>
  );
}

/** What the official register said about the number, and where the proof is kept. */
function RegisterCheck({ errors }: { errors: FormErrors }) {
  const [today] = useState(() => formatIsoDate(new Date()));
  return (
    <fieldset className="flex flex-col gap-4">
      <legend className="sr-only">{m.console_register()}</legend>
      <Notice title={m.console_register_note()} />
      <div className="grid items-start gap-4 sm:grid-cols-2">
        <Field label={m.console_register_date()} error={errors.checkedOn}>
          <DatePicker name="checkedOn" required defaultValue={today} max={today} />
        </Field>
        <Field
          label={m.console_register_type()}
          hint={m.console_register_type_hint()}
          error={errors.registryUnitType}
        >
          <Select
            name="registryUnitType"
            required
            placeholder={m.group_prompt()}
            options={LEVELS.filter((value) => value !== "office").map((value) => ({
              value,
              label: levelInfo(value).label,
            }))}
          />
        </Field>
      </div>
      <EvidenceField hint={m.console_register_evidence_hint()} errors={errors} />
    </fieldset>
  );
}
