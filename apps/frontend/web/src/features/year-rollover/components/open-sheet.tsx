import type { YearRollover } from "@cendekia/api-client/roster";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Checkbox } from "@cendekia/ui/components/checkbox";
import { useState } from "react";

import { FormError } from "~/api/errors";
import { Facts } from "~/components/display/fact-list";
import { FormDialog } from "~/components/forms/form-sheet";

import { rolloverApi } from "../hooks/rollover-api";
import { totals } from "../model/plan";
import { CheckRows } from "./check-rows";
import { ReferenceField } from "./reference-field";

/** The principal's last look: who moves, what stays open, and the letter that decides it. */
export function OpenSheet({
  unit,
  plan,
  onOpened,
  onClose,
}: {
  unit: string;
  plan: YearRollover;
  onOpened: (plan: YearRollover) => void;
  onClose: () => void;
}) {
  const [read, setRead] = useState(false);
  const sum = totals(plan.classes);
  const warned = plan.checks.length > 0;
  return (
    <FormDialog
      title={m.roll_open({ year: plan.targetYearName })}
      description={m.roll_open_about({ from: plan.sourceYearName })}
      submit={m.roll_open_action()}
      send={async (_, form) => {
        if (warned && !read) throw new FormError(m.roll_open_warnings_needed());
        const reference = form.get("reference");
        return rolloverApi.open(unit, plan, {
          approvalReference: typeof reference === "string" ? reference.trim() : "",
          acknowledgeWarnings: read,
        });
      }}
      onSaved={onOpened}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <Facts
            items={[
              { label: m.roll_promoted(), value: formatNumber(sum.promoted) },
              { label: m.roll_repeated(), value: formatNumber(sum.repeated) },
              { label: m.roll_graduated(), value: formatNumber(sum.graduated) },
            ]}
          />
          {warned && (
            <div className="rounded-lg bg-subtle">
              <CheckRows checks={plan.checks} done={false} />
              <label className="flex min-h-11 cursor-pointer items-center gap-2.5 border-t px-5 py-3 text-sm">
                <Checkbox
                  checked={read}
                  onCheckedChange={(on) => {
                    changed();
                    setRead(on === true);
                  }}
                />
                {m.roll_open_warnings()}
              </label>
            </div>
          )}
          <ReferenceField
            name="reference"
            label={m.roll_open_reference()}
            error={errors.reference}
          />
        </>
      )}
    </FormDialog>
  );
}
