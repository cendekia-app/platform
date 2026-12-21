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
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";

import type { Fields, Problems } from "../model/student-form";

type Props = {
  fields: Fields;
  errors: Problems;
  editing: boolean;
  change: (key: keyof Fields, value: string) => void;
};
const control = "block h-10 w-full min-w-0 rounded-lg bg-card px-3 shadow-control";
export function StudentFields({ fields, change, errors, editing }: Props) {
  function input(key: keyof Fields, label: string, maxLength?: number, numeric = false) {
    const required = ["fullName", "birthDate", "originSchoolName"].includes(key);
    return (
      <Field label={label} optional={!required} error={errors[key]}>
        <Input
          type={key === "birthDate" ? "date" : "text"}
          inputMode={numeric ? "numeric" : undefined}
          required={required}
          maxLength={maxLength}
          value={fields[key]}
          onChange={(e) => change(key, e.target.value)}
        />
      </Field>
    );
  }
  return (
    <>
      {input("fullName", m.staff_name(), createStudentBodyFullNameMax)}
      <Field label={m.staff_gender()} htmlFor="gender" error={errors.gender}>
        <select
          className={control}
          id="gender"
          required
          value={fields.gender}
          onChange={(e) => change("gender", e.target.value)}
        >
          <option value="">{m.pupil_blank()}</option>
          <option value="male">{m.staff_male()}</option>
          <option value="female">{m.staff_female()}</option>
        </select>
      </Field>
      {input("birthDate", m.pupil_birthday())}
      {input("birthPlace", m.pupil_birthplace(), createStudentBodyBirthPlaceMax)}
      <Field label={m.pupil_address()} htmlFor="address" optional className="sm:col-span-2">
        <textarea
          id="address"
          rows={2}
          className="w-full rounded-lg bg-card p-2 shadow-control"
          maxLength={createStudentBodyAddressMax}
          value={fields.address}
          onChange={(e) => change("address", e.target.value)}
        />
      </Field>
      {!editing && (
        <>
          <Field label={m.pupil_entry()} htmlFor="entry">
            <select
              id="entry"
              className={control}
              value={fields.kind}
              onChange={(e) => change("kind", e.target.value)}
            >
              <option value="new">{m.pupil_fresh()}</option>
              <option value="transfer_in">{m.pupil_transfer()}</option>
            </select>
          </Field>
          {fields.kind === "transfer_in" && (
            <>
              {input(
                "originSchoolName",
                m.pupil_origin(),
                createStudentBodyAdmissionTwoOriginSchoolNameMax,
              )}
              {input("originNpsn", m.pupil_npsn(), createStudentBodyAdmissionThreeOriginNpsnMax)}
            </>
          )}
        </>
      )}
      {input("nis", m.pupil_nis(), createStudentBodyNisMax)}
      <p className="text-sm text-muted-foreground sm:col-span-2">
        {editing ? m.pupil_replace() : m.pupil_optional()}
      </p>
      {input("nisn", m.pupil_nisn(), createStudentBodyNisnMax, true)}
      {input("nik", m.staff_nik(), createStudentBodyNikMax, true)}
      <p className="text-sm text-muted-foreground sm:col-span-2">{m.pupil_pending()}</p>
    </>
  );
}
