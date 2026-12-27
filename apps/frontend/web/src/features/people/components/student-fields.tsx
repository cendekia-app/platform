import {
  createStudentBodyAddressMax,
  createStudentBodyAdmissionTwoOriginSchoolNameMax,
  createStudentBodyAdmissionThreeOriginNpsnMax,
  createStudentBodyBirthPlaceMax,
  createStudentBodyFullNameMax,
  createStudentBodyNikMax,
  createStudentBodyNisMax,
  createStudentBodyNisnMax,
} from "@cendekia/contracts/people";
import { m } from "@cendekia/i18n/messages";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { DateInput } from "@cendekia/ui/components/date-input";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Textarea } from "@cendekia/ui/components/textarea";
import { isDate, longDate } from "@cendekia/ui/lib/calendar";
import type { ReactNode } from "react";

import type { Fields, Problems } from "../model/student-form";

type Props = {
  fields: Fields;
  errors: Problems;
  editing: boolean;
  change: (key: keyof Fields, value: string) => void;
};

export function StudentFields({ fields, change, errors, editing }: Props) {
  function input(
    key: keyof Fields,
    label: string,
    options: { max?: number; numeric?: boolean; hint?: string; wide?: boolean } = {},
  ) {
    const required = ["fullName", "originSchoolName"].includes(key);
    return (
      <Field
        label={label}
        optional={!required}
        hint={options.hint}
        error={errors[key]}
        className={options.wide ? "sm:col-span-2" : undefined}
      >
        <Input
          inputMode={options.numeric ? "numeric" : undefined}
          required={required}
          maxLength={options.max}
          value={fields[key]}
          onChange={(e) => change(key, e.target.value)}
        />
      </Field>
    );
  }
  const choice = (
    key: "gender" | "kind",
    label: string,
    options: readonly (readonly [string, string])[],
  ) => (
    <Field label={label} error={errors[key]} className="sm:col-span-2">
      <ChoiceGroup
        className="grid grid-cols-2"
        value={fields[key]}
        onValueChange={(value) => change(key, value)}
      >
        {options.map(([value, text]) => (
          <ChoiceItem key={value} value={value}>
            {text}
          </ChoiceItem>
        ))}
      </ChoiceGroup>
    </Field>
  );
  return (
    <>
      <Section title={m.pupil_section_identity()}>
        {input("fullName", m.staff_name(), { max: createStudentBodyFullNameMax, wide: true })}
        {choice("gender", m.staff_gender(), [
          ["female", m.staff_female()],
          ["male", m.staff_male()],
        ])}
        {input("birthPlace", m.pupil_birthplace(), { max: createStudentBodyBirthPlaceMax })}
        <Field
          label={m.pupil_birthday()}
          hint={isDate(fields.birthDate) ? longDate(fields.birthDate) : m.date_input_hint()}
          error={errors.birthDate}
        >
          <DateInput
            required
            value={fields.birthDate}
            onChange={(value) => change("birthDate", value)}
          />
        </Field>
        <Field label={m.pupil_address()} optional className="sm:col-span-2">
          <Textarea
            maxLength={createStudentBodyAddressMax}
            value={fields.address}
            onChange={(e) => change("address", e.target.value)}
          />
        </Field>
      </Section>
      {!editing && (
        <Section title={m.pupil_section_admission()}>
          {choice("kind", m.pupil_entry(), [
            ["new", m.pupil_fresh()],
            ["transfer_in", m.pupil_transfer()],
          ])}
          {fields.kind === "transfer_in" && (
            <>
              {input("originSchoolName", m.pupil_origin(), {
                max: createStudentBodyAdmissionTwoOriginSchoolNameMax,
              })}
              {input("originNpsn", m.pupil_npsn(), {
                max: createStudentBodyAdmissionThreeOriginNpsnMax,
              })}
            </>
          )}
        </Section>
      )}
      <Section title={m.pupil_section_numbers()}>
        {input("nis", m.pupil_nis(), {
          max: createStudentBodyNisMax,
          hint: editing ? undefined : m.transfer_nis_hint(),
          wide: true,
        })}
        {input("nisn", m.pupil_nisn(), {
          max: createStudentBodyNisnMax,
          numeric: true,
          hint: m.pupil_pending(),
        })}
        {input("nik", m.staff_nik(), {
          max: createStudentBodyNikMax,
          numeric: true,
          hint: editing ? m.pupil_replace() : undefined,
        })}
      </Section>
    </>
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
