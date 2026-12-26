import { formatIsoDate, formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { useState } from "react";

import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { coopApi } from "../hooks/coop-api";

/** Gives the shares out as the meeting decided. It cannot be undone (0071 FR-019). */
export function ApproveDialog({
  unit,
  year,
  amount,
  members,
  onSaved,
  onClose,
}: {
  unit: string;
  year: number;
  amount: number;
  members: number;
  onSaved: (text: string) => void;
  onClose: () => void;
}) {
  const [today] = useState(() => formatIsoDate(new Date()));
  return (
    <FormDialog
      title={m.cps_approve_of({ year: String(year) })}
      description={m.cps_approve_about({
        amount: formatRupiah(amount),
        count: formatNumber(members),
      })}
      submit={m.cps_approve()}
      send={(_, form) =>
        coopApi.approve(unit, year, { meetingOn: formText(form, "meetingOn"), amount })
      }
      onSaved={() => onSaved(m.cps_given())}
      onClose={onClose}
    >
      {(errors, changed) => (
        <Field label={m.cps_meeting_on()} error={errors.meetingOn}>
          <DatePicker
            name="meetingOn"
            required
            min={`${year + 1}-01-01`}
            max={today}
            onChange={changed}
          />
        </Field>
      )}
    </FormDialog>
  );
}
