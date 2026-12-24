import type { Application } from "@cendekia/api-client/admission";
import { m } from "@cendekia/i18n/messages";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { DateInput } from "@cendekia/ui/components/date-input";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Select } from "@cendekia/ui/components/select";
import { isDate, longDate } from "@cendekia/ui/lib/calendar";
import { useState, type ReactNode } from "react";

import { relationships } from "../model/form";

/** The child and the guardian: the same questions at the counter and on the family's own form. */
export function FamilyFields({
  family,
  errors,
  changed,
}: {
  family?: Pick<Application, "child" | "guardian"> | undefined;
  errors: Readonly<Record<string, string>>;
  changed: () => void;
}) {
  const [birthDate, setBirthDate] = useState(family?.child?.birthDate ?? "");
  return (
    <>
      <Section title={m.adm_child()}>
        <Field label={m.staff_name()} error={errors.name} className="sm:col-span-2">
          <Input name="name" required maxLength={150} defaultValue={family?.child?.name} />
        </Field>
        <Field label={m.staff_gender()} error={errors.gender} className="sm:col-span-2">
          <ChoiceGroup
            name="gender"
            required
            className="grid grid-cols-2"
            defaultValue={family?.child?.gender}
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
          <Input name="birthPlace" maxLength={100} defaultValue={family?.child?.birthPlace} />
        </Field>
        <Field label={m.adm_previous_school()} optional error={errors.previousSchool}>
          <Input
            name="previousSchool"
            maxLength={200}
            defaultValue={family?.child?.previousSchool}
          />
        </Field>
        <Field label={m.pupil_nisn()} optional error={errors.nisn}>
          <Input
            name="nisn"
            inputMode="numeric"
            maxLength={10}
            pattern="[0-9]{10}"
            title={m.pupil_bad_nisn()}
            defaultValue={family?.child?.nisn}
          />
        </Field>
      </Section>
      <Section title={m.adm_guardian()}>
        <Field label={m.staff_name()} error={errors.guardianName} className="sm:col-span-2">
          <Input
            name="guardianName"
            required
            maxLength={150}
            defaultValue={family?.guardian?.name}
          />
        </Field>
        <Field label={m.adm_relationship()} error={errors.relationship}>
          <Select
            name="relationship"
            required
            placeholder={m.adm_relationship_pick()}
            defaultValue={family?.guardian?.relationship}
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
            defaultValue={family?.guardian?.phone}
          />
        </Field>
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
