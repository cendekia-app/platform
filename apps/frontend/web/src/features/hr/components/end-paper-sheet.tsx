import type { Employee, StaffContract } from "@cendekia/api-client/hr";
import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";

import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { hrApi } from "../hooks/hr-api";

/** Closes a contract before its last day. */
export function EndPaperSheet({
  unit,
  paper,
  onSaved,
  onClose,
}: {
  unit: string;
  paper: StaffContract;
  onSaved: (next: Employee) => void;
  onClose: () => void;
}) {
  return (
    <FormDialog
      title={m.hr_end()}
      description={m.hr_end_about()}
      submit={m.hr_end_submit()}
      send={(_, form) =>
        hrApi.endPaper(unit, paper, {
          endedOn: formText(form, "endedOn"),
          reason: formText(form, "reason"),
        })
      }
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <Field label={m.hr_ends_on()} error={errors.endedOn}>
            <DatePicker
              name="endedOn"
              required
              min={paper.startsOn}
              max={paper.endsOn}
              onChange={changed}
            />
          </Field>
          <Field label={m.hr_reason()} error={errors.reason}>
            <Input name="reason" required maxLength={300} pattern=".*\S.*" />
          </Field>
        </>
      )}
    </FormDialog>
  );
}
