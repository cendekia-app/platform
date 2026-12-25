import type { Grant, GrantReport } from "@cendekia/api-client/quality";
import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { useState } from "react";

import { FormDialog } from "~/components/forms/form-sheet";

import { grantApi } from "../hooks/quality-api";
import { reportState } from "../model/grant";

/** Notes the day a report went out. Clearing the day takes the note back. */
export function ReportDialog({
  unit,
  grant,
  report,
  onSaved,
  onClose,
}: {
  unit: string;
  grant: Grant;
  report: GrantReport;
  onSaved: (saved: Grant) => void;
  onClose: () => void;
}) {
  const [sentOn, setSentOn] = useState(report.sentOn ?? grant.today);
  return (
    <FormDialog
      title={reportState(report).title}
      submit={m.acc_save()}
      send={() => grantApi.report(unit, grant, { stage: report.stage, ...(sentOn && { sentOn }) })}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <Field label={m.bos_report_day()} error={errors.sentOn}>
          <DatePicker
            name="sentOn"
            // Only a day that was noted before can be taken back.
            required={!report.sentOn}
            today={grant.today}
            min={`${grant.year}-01-01`}
            max={grant.today}
            value={sentOn}
            onChange={(next) => {
              changed();
              setSentOn(next);
            }}
          />
        </Field>
      )}
    </FormDialog>
  );
}
