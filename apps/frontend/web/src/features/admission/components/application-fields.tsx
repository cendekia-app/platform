import type { Application, Intake, IntakeDocumentsItem } from "@cendekia/api-client/admission";
import { m } from "@cendekia/i18n/messages";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { DateInput } from "@cendekia/ui/components/date-input";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Select } from "@cendekia/ui/components/select";
import { isDate, longDate } from "@cendekia/ui/lib/calendar";
import { useState, type ReactNode } from "react";

import { CheckList } from "~/components/forms/check-list";

import { relationships } from "../model/form";
import { documents } from "../model/intake";

type Errors = Readonly<Record<string, string>>;

/** The counter form: the child, the guardian, and the originals the operator has in hand. */
export function ApplicationFields({
  wave,
  row,
  errors,
  seen,
  onSeen,
  changed,
}: {
  wave: Intake;
  row?: Application;
  errors: Errors;
  seen: IntakeDocumentsItem[];
  onSeen: (seen: IntakeDocumentsItem[]) => void;
  changed: () => void;
}) {
  return (
    <>
      <ChildFields child={row?.child} errors={errors} changed={changed} />
      <GuardianFields guardian={row?.guardian} errors={errors} changed={changed} />
      {wave.documents.length > 0 && (
        <CheckList
          label={m.adm_documents_seen()}
          options={wave.documents.map((key) => ({ value: key, label: documents[key]() }))}
          value={seen}
          onChange={(next) => {
            changed();
            onSeen(wave.documents.filter((key) => next.includes(key)));
          }}
        />
      )}
      {wave.order === "score" && (
        <Field label={m.adm_score()} optional hint={m.adm_score_hint()} error={errors.score}>
          <Input
            name="score"
            inputMode="decimal"
            maxLength={6}
            className="max-w-40"
            pattern="(100|[0-9]{1,2})([.,][0-9]{1,2})?"
            title={m.adm_bad_score()}
            defaultValue={row?.score?.toString().replace(".", ",")}
          />
        </Field>
      )}
    </>
  );
}

function ChildFields({
  child,
  errors,
  changed,
}: {
  child: Application["child"];
  errors: Errors;
  changed: () => void;
}) {
  const [birthDate, setBirthDate] = useState(child?.birthDate ?? "");
  return (
    <Section title={m.adm_child()}>
      <Field label={m.staff_name()} error={errors.name} className="sm:col-span-2">
        <Input name="name" required maxLength={150} defaultValue={child?.name} />
      </Field>
      <Field label={m.staff_gender()} error={errors.gender} className="sm:col-span-2">
        <ChoiceGroup
          name="gender"
          required
          className="grid grid-cols-2"
          defaultValue={child?.gender}
          onValueChange={changed}
        >
          <ChoiceItem value="female">{m.staff_female()}</ChoiceItem>
          <ChoiceItem value="male">{m.staff_male()}</ChoiceItem>
        </ChoiceGroup>
      </Field>
      <Field
        label={m.pupil_birthday()}
        hint={isDate(birthDate) ? longDate(birthDate) : m.date_input_hint()}
        error={errors.birthDate}
      >
        <DateInput name="birthDate" required value={birthDate} onChange={setBirthDate} />
      </Field>
      <Field label={m.pupil_birthplace()} optional error={errors.birthPlace}>
        <Input name="birthPlace" maxLength={100} defaultValue={child?.birthPlace} />
      </Field>
      <Field label={m.adm_previous_school()} optional error={errors.previousSchool}>
        <Input name="previousSchool" maxLength={200} defaultValue={child?.previousSchool} />
      </Field>
      <Field label={m.pupil_nisn()} optional error={errors.nisn}>
        <Input
          name="nisn"
          inputMode="numeric"
          maxLength={10}
          pattern="[0-9]{10}"
          title={m.pupil_bad_nisn()}
          defaultValue={child?.nisn}
        />
      </Field>
    </Section>
  );
}

function GuardianFields({
  guardian,
  errors,
  changed,
}: {
  guardian: Application["guardian"];
  errors: Errors;
  changed: () => void;
}) {
  return (
    <Section title={m.adm_guardian()}>
      <Field label={m.staff_name()} error={errors.guardianName} className="sm:col-span-2">
        <Input name="guardianName" required maxLength={150} defaultValue={guardian?.name} />
      </Field>
      <Field label={m.adm_relationship()} error={errors.relationship}>
        <Select
          name="relationship"
          required
          placeholder={m.adm_relationship_pick()}
          defaultValue={guardian?.relationship}
          onValueChange={changed}
          options={Object.entries(relationships).map(([value, label]) => ({
            value,
            label: label(),
          }))}
        />
      </Field>
      <Field label={m.family_phone()} error={errors.phone}>
        <Input
          name="phone"
          type="tel"
          required
          maxLength={24}
          pattern="[+]?[0-9 ().\-]{9,24}"
          title={m.adm_bad_phone()}
          defaultValue={guardian?.phone}
        />
      </Field>
    </Section>
  );
}

function Section({ title, children }: { title: string; children: ReactNode }) {
  return (
    <section className="flex flex-col gap-4">
      <h3 className="text-md font-semibold">{title}</h3>
      <div className="grid gap-4 sm:grid-cols-2">{children}</div>
    </section>
  );
}
