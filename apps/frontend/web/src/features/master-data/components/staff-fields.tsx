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
import { Input } from "@cendekia/ui/components/input";
import { useState } from "react";

import { identifiers, positions } from "../model/staff";
import { control } from "./group-editor";

const labels = { nik: m.staff_nik, nip: m.staff_nip, nuptk: m.staff_nuptk, email: m.staff_email };
type Identifier = (typeof identifiers)[number];
function IdentifierField({ kind, required = false }: { kind: Identifier; required?: boolean }) {
  const digits =
    kind === "nip"
      ? createStaffBodyNipMax
      : kind === "nik"
        ? createStaffBodyNikMax
        : createStaffBodyNuptkMax;
  return (
    <label>
      {labels[kind]()}
      {kind === "email" ? (
        <Input name={kind} type="email" maxLength={createStaffBodyEmailMax} required={required} />
      ) : (
        <Input
          name={kind}
          inputMode="numeric"
          pattern={"[0-9]{" + digits + "}"}
          maxLength={digits}
          required={required}
        />
      )}
    </label>
  );
}

export function Lookup() {
  const [kind, setKind] = useState<Identifier>("nuptk");
  return (
    <>
      <p>{m.staff_lookup()}</p>
      <label>
        {m.staff_identifier()}
        <select
          className={control}
          value={kind}
          onChange={(event) => setKind(event.target.value as Identifier)}
        >
          {identifiers.map((k) => (
            <option key={k} value={k}>
              {labels[k]()}
            </option>
          ))}
        </select>
      </label>
      <IdentifierField key={kind} kind={kind} required />
    </>
  );
}

export function Registration() {
  return (
    <>
      <label>
        {m.staff_name()}
        <Input name="fullName" required maxLength={createStaffBodyFullNameMax} pattern=".*\S.*" />
      </label>
      <label>
        {m.staff_gender()}
        <select className={control} name="gender" required defaultValue="">
          <option disabled value="">
            —
          </option>
          <option value="female">{m.staff_female()}</option>
          <option value="male">{m.staff_male()}</option>
        </select>
      </label>
      {identifiers.map((kind) => (
        <IdentifierField key={kind} kind={kind} />
      ))}
      <label>
        {m.staff_phone()}
        <Input
          name="phone"
          type="tel"
          pattern={createStaffBodyPhoneRegExp.source}
          maxLength={createStaffBodyPhoneMax}
        />
      </label>
    </>
  );
}

export function AssignmentFields({ current }: { current?: FirstAssignmentPosition | undefined }) {
  return (
    <>
      <label>
        {m.staff_position()}
        <select className={control} name="position" required defaultValue={current ?? ""}>
          <option disabled value="">
            —
          </option>
          {Object.values(FirstAssignmentPosition).map((k) => (
            <option key={k} value={k}>
              {positions[k]()}
            </option>
          ))}
        </select>
      </label>
      {!current && (
        <label>
          {m.staff_start()}
          <Input name="startsOn" type="date" required />
        </label>
      )}
    </>
  );
}
