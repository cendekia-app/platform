import type { Contribution } from "@cendekia/api-client/accounting";
import { formatCalendarMonth } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { Select } from "@cendekia/ui/components/select";

import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { transfersApi } from "../hooks/transfers-api";
import { lastMonths } from "../model/transfers";

/** Stops a contribution after a month, or takes back one that no school paid yet. */
export function EndContributionDialog({
  unit,
  one,
  today,
  onSaved,
  onClose,
}: {
  unit: string;
  one: Contribution;
  today: string;
  onSaved: () => void;
  onClose: () => void;
}) {
  const { months, never } = lastMonths(one, today);
  return (
    <FormDialog
      title={m.acc_due_end()}
      description={m.acc_due_end_about()}
      submit={m.acc_due_end()}
      send={(_key, form) => transfersApi.end(unit, one, `${formText(form, "lastMonth")}-01`)}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors) => (
        <Field label={m.acc_due_last()} error={errors.lastMonth}>
          <Select
            name="lastMonth"
            required
            placeholder={m.group_prompt()}
            options={[
              ...months.map((value) => ({ value, label: formatCalendarMonth(value) })),
              ...(never ? [{ value: never, label: m.acc_due_never() }] : []),
            ]}
          />
        </Field>
      )}
    </FormDialog>
  );
}
