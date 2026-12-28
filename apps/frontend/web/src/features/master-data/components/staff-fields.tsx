import { FirstAssignmentPosition } from "@cendekia/api-client/people";
import {
  createStaffBodyNipMax,
  createStaffBodyNikMax,
  createStaffBodyNuptkMax,
  createStaffBodyPhoneRegExp,
  createStaffBodyPhoneMax,
  createStaffBodyEmailMax,
  createStaffBodyFullNameMax,
} from "@cendekia/contracts/people";
import { m } from "@cendekia/i18n/messages";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Select } from "@cendekia/ui/components/select";
import { useState } from "react";

import { positions } from "~/lib/positions";

import { identifiers } from "../model/staff";

const labels = { nik: m.staff_nik, nip: m.staff_nip, nuptk: m.staff_nuptk, email: m.staff_email };
/** What is wrong with each named field, from useFormCheck. */
export type Errors = Readonly<Record<string, string>>;

type Identifier = (typeof identifiers)[number];
function IdentifierField({
  kind,
  errors,
  required = false,
}: {
  kind: Identifier;
  errors: Errors;
  required?: boolean;
}) {
  const digits =
    kind === "nip"
      ? createStaffBodyNipMax
      : kind === "nik"
        ? createStaffBodyNikMax
        : createStaffBodyNuptkMax;
  return (
    <Field label={labels[kind]()} optional={!required} error={errors[kind]}>
      {kind === "email" ? (
        <Input name={kind} type="email" maxLength={createStaffBodyEmailMax} required={required} />
      ) : (
        <Input
          name={kind}
          inputMode="numeric"
          pattern={"[0-9]{" + digits + "}"}
          title={m.staff_digits({ count: digits })}
          maxLength={digits}
          required={required}
        />
      )}
    </Field>
  );
}

export function Lookup({ errors }: { errors: Errors }) {
  const [kind, setKind] = useState<Identifier>("nuptk");
  return (
    <div className="flex flex-col gap-4">
      <p className="text-sm text-muted-foreground">{m.staff_lookup()}</p>
      <Field label={m.staff_identifier()}>
        <ChoiceGroup
          className="grid grid-cols-2"
          value={kind}
          onValueChange={(value) => setKind(identifiers.find((k) => k === value) ?? "nuptk")}
        >
          {identifiers.map((k) => (
            <ChoiceItem key={k} value={k}>
              {labels[k]()}
            </ChoiceItem>
          ))}
        </ChoiceGroup>
      </Field>
      <IdentifierField key={kind} kind={kind} errors={errors} required />
    </div>
  );
}

export function Registration({ errors }: { errors: Errors }) {
  return (
    <>
      <section className="flex flex-col gap-4">
        <h3 className="text-md font-semibold">{m.pupil_section_identity()}</h3>
        <Field label={m.staff_name()} error={errors.fullName}>
          <Input name="fullName" required maxLength={createStaffBodyFullNameMax} pattern=".*\S.*" />
        </Field>
        <Field label={m.staff_gender()} error={errors.gender}>
          <ChoiceGroup className="grid grid-cols-2" name="gender" required>
            <ChoiceItem value="female">{m.staff_female()}</ChoiceItem>
            <ChoiceItem value="male">{m.staff_male()}</ChoiceItem>
          </ChoiceGroup>
        </Field>
        <Field label={m.staff_phone()} optional error={errors.phone}>
          <Input
            name="phone"
            type="tel"
            pattern={createStaffBodyPhoneRegExp.source}
            maxLength={createStaffBodyPhoneMax}
            title={m.staff_phone_format()}
            placeholder="+62"
          />
        </Field>
      </section>
      <section className="flex flex-col gap-4">
        <h3 className="text-md font-semibold">{m.staff_numbers()}</h3>
        <div className="grid gap-4 sm:grid-cols-2">
          {identifiers.map((kind) => (
            <IdentifierField key={kind} kind={kind} errors={errors} />
          ))}
        </div>
      </section>
    </>
  );
}

export function AssignmentFields({
  current,
  errors,
}: {
  current?: FirstAssignmentPosition | undefined;
  errors: Errors;
}) {
  return (
    <div className="grid gap-4 sm:grid-cols-2">
      <Field label={m.staff_position()} error={errors.position}>
        <Select
          name="position"
          required
          defaultValue={current}
          placeholder={m.group_prompt()}
          options={Object.values(FirstAssignmentPosition).map((k) => ({
            value: k,
            label: positions[k](),
          }))}
        />
      </Field>
      {!current && (
        <Field label={m.staff_start()} error={errors.startsOn}>
          <DatePicker name="startsOn" required />
        </Field>
      )}
    </div>
  );
}
