import { formatIsoDate, formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { useQueryClient } from "@tanstack/react-query";
import { useState } from "react";

import { FormError, problemCode } from "~/api/errors";
import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { coopApi, keys } from "../hooks/coop-api";

/** Gives the shares out as the meeting decided. It cannot be undone (0071 FR-019). */
export function ApproveDialog({
  unit,
  year,
  amount: total,
  version: revision,
  members: count,
  onSaved,
  onClose,
}: {
  unit: string;
  year: number;
  amount: number;
  version: number;
  members: number;
  onSaved: (text: string) => void;
  onClose: () => void;
}) {
  const client = useQueryClient();
  const [{ amount, version, members }] = useState({
    amount: total,
    version: revision,
    members: count,
  });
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
        coopApi
          .approve(unit, year, { meetingOn: formText(form, "meetingOn"), amount, version })
          .catch((error: unknown) => {
            if (problemCode(error) !== "profit-changed") throw error;
            void client.invalidateQueries({ queryKey: keys.year(unit, year) });
            throw new FormError(m.cps_stale());
          })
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
