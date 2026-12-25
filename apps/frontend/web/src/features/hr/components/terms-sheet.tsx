import type { Employee, EmploymentForm } from "@cendekia/api-client/hr";
import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Select } from "@cendekia/ui/components/select";
import { useState } from "react";

import { Check } from "~/components/forms/check";
import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { hrApi } from "../hooks/hr-api";
import { educationLabel, statusLabel } from "../model/employee";

const statuses = ["permanent", "contract", "honorary", "civil_servant"] as const;
const levels = ["sma", "diploma", "s1", "s2", "s3"] as const;
const unknown = "unknown";

/** On what terms somebody works at the school. */
export function TermsSheet({
  unit,
  one,
  onSaved,
  onClose,
}: {
  unit: string;
  one: Employee;
  onSaved: (next: Employee) => void;
  onClose: () => void;
}) {
  const { employment } = one;
  const [status, setStatus] = useState<EmploymentForm["status"]>(employment?.status ?? "permanent");
  const [education, setEducation] = useState(employment?.education);
  const [certified, setCertified] = useState(employment?.certified ?? false);
  return (
    <FormDialog
      title={m.hr_terms()}
      submit={m.hr_save()}
      send={(_, form) => {
        const joinedOn = formText(form, "joinedOn");
        return hrApi.saveTerms(unit, one, {
          status,
          certified,
          ...(joinedOn ? { joinedOn } : {}),
          ...(education ? { education } : {}),
        });
      }}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <Field label={m.hr_status()}>
            <Select
              value={status}
              onValueChange={(next) => {
                changed();
                setStatus(statuses.find((known) => known === next) ?? status);
              }}
              options={statuses.map((value) => ({ value, label: statusLabel[value]() }))}
            />
          </Field>
          <Field label={m.hr_joined_on()} error={errors.joinedOn}>
            <DatePicker
              name="joinedOn"
              clearable
              defaultValue={employment?.joinedOn}
              onChange={changed}
            />
          </Field>
          <Field label={m.hr_education()}>
            <Select
              value={education ?? unknown}
              onValueChange={(next) => {
                changed();
                setEducation(levels.find((known) => known === next));
              }}
              options={[
                { value: unknown, label: m.hr_unknown() },
                ...levels.map((value) => ({ value, label: educationLabel[value]() })),
              ]}
            />
          </Field>
          <Check
            label={m.hr_certified()}
            checked={certified}
            onChange={(next) => {
              changed();
              setCertified(next);
            }}
          />
        </>
      )}
    </FormDialog>
  );
}
