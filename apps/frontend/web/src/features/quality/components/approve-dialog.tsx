import type { Grant } from "@cendekia/api-client/quality";
import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useState } from "react";

import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { grantApi } from "../hooks/quality-api";
import { limitText } from "../model/grant";

/** The principal fixes the plan after the meeting. A plan outside a limit needs a reason. */
export function ApproveDialog({
  unit,
  grant,
  onDone,
  onClose,
}: {
  unit: string;
  grant: Grant;
  onDone: (saved: Grant) => void;
  onClose: () => void;
}) {
  const [metOn, setMetOn] = useState("");
  const broken = grant.limits
    .filter((limit) => limit.broken)
    .map((limit) => limitText(limit, "planned"));
  return (
    <FormDialog
      title={m.bos_approve_ask({ title: grant.title, year: grant.year })}
      description={m.bos_approve_about()}
      submit={m.bos_approve()}
      send={(_key, form) =>
        grantApi.approve(unit, grant, { metOn, reason: formText(form, "reason") })
      }
      onSaved={onDone}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <Field label={m.bos_met_on()} error={errors.metOn}>
            <DatePicker
              name="metOn"
              required
              today={grant.today}
              max={grant.today}
              value={metOn}
              onChange={(next) => {
                changed();
                setMetOn(next);
              }}
            />
          </Field>
          {broken.length > 0 && (
            <>
              <div className="rounded-lg bg-warning-soft p-4 text-sm">
                <p className="font-medium">{m.bos_breaks()}</p>
                <ul className="mt-1.5 flex flex-col gap-1">
                  {broken.map(({ name, text }) => (
                    <li key={name}>
                      {name}: {text}
                    </li>
                  ))}
                </ul>
              </div>
              <Field label={m.bos_break_reason()} error={errors.reason}>
                <Textarea
                  name="reason"
                  required
                  maxLength={500}
                  placeholder={m.bos_break_example()}
                />
              </Field>
            </>
          )}
        </>
      )}
    </FormDialog>
  );
}
