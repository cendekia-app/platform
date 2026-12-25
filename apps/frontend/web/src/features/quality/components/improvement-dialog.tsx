import type { Improvement } from "@cendekia/api-client/quality";
import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useState } from "react";

import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { evaluationApi } from "../hooks/quality-api";

type State = "open" | "done" | "cancelled";
const stateOf = (one?: Improvement): State =>
  one?.cancelled ? "cancelled" : one?.doneOn ? "done" : "open";

/** Adds what will be done about an item, or says how it went. */
export function ImprovementDialog({
  unit,
  year,
  item,
  today,
  one,
  onSaved,
  onClose,
}: {
  unit: string;
  year: number;
  item: number;
  today: string;
  one?: Improvement;
  onSaved: () => void;
  onClose: () => void;
}) {
  const [state, setState] = useState(() => stateOf(one));
  const [dueOn, setDueOn] = useState(one?.dueOn ?? "");
  const [doneOn, setDoneOn] = useState(one?.doneOn ?? today);
  return (
    <FormDialog
      title={one ? m.fix_edit() : m.fix_add()}
      description={m.evl_item({ number: item })}
      submit={m.evl_save()}
      send={(key, form) => {
        const done = state === "done" && { doneOn, doneNote: formText(form, "doneNote") };
        const body = {
          item,
          plan: formText(form, "plan"),
          lead: formText(form, "lead"),
          dueOn,
          cancelled: state === "cancelled",
          ...done,
        };
        return one
          ? evaluationApi.saveImprovement(unit, one, body)
          : evaluationApi.improve(unit, year, key, body);
      }}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <Field label={m.fix_plan()} error={errors.plan}>
            <Textarea
              name="plan"
              required
              maxLength={500}
              placeholder={m.fix_plan_example()}
              defaultValue={one?.plan}
            />
          </Field>
          <Field label={m.fix_lead()} error={errors.lead}>
            <Input
              name="lead"
              required
              maxLength={100}
              pattern=".*\S.*"
              placeholder={m.fix_lead_example()}
              defaultValue={one?.lead}
            />
          </Field>
          <Field label={m.fix_due()} error={errors.dueOn}>
            <DatePicker
              name="dueOn"
              required
              today={today}
              value={dueOn}
              onChange={(next) => {
                changed();
                setDueOn(next);
              }}
            />
          </Field>
          {one && (
            <Field label={m.fix_state()}>
              <Segmented
                fill
                label={m.fix_state()}
                value={state}
                onChange={(next) => {
                  changed();
                  setState(next);
                }}
                options={[
                  { value: "open", label: m.fix_open() },
                  { value: "done", label: m.fix_done() },
                  { value: "cancelled", label: m.fix_cancelled() },
                ]}
              />
            </Field>
          )}
          {one && state === "done" && (
            <>
              <Field label={m.fix_done_on()} error={errors.doneOn}>
                <DatePicker
                  name="doneOn"
                  required
                  today={today}
                  max={today}
                  value={doneOn}
                  onChange={(next) => {
                    changed();
                    setDoneOn(next);
                  }}
                />
              </Field>
              <Field label={m.fix_done_note()}>
                <Textarea name="doneNote" maxLength={500} defaultValue={one.doneNote} />
              </Field>
            </>
          )}
        </>
      )}
    </FormDialog>
  );
}
