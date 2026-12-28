import type { NewStepResult, StepResult } from "@cendekia/api-client/admission";
import { m } from "@cendekia/i18n/messages";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useState } from "react";

import { FormError } from "~/api/errors";
import { FormDialog } from "~/components/forms/form-sheet";

import { stepsApi } from "../hooks/steps-api";
import { text } from "../model/form";
import { stepName, verdicts, type StepKind } from "../model/steps";

/** What came of one step for one child. A correction names the result it replaces, so nobody overwrites one unseen. */
export function ResultDialog({
  unit,
  child,
  step,
  marked,
  result,
  submit = m.adm_save(),
  onSaved,
  onClose,
}: {
  unit: string;
  child: { id: string; name: string };
  step: StepKind;
  /** The step counts towards the score, so it needs a mark. */
  marked: boolean;
  result?: StepResult | undefined;
  submit?: string;
  onSaved: (result: StepResult) => void;
  onClose: () => void;
}) {
  const [absent, setAbsent] = useState(result?.outcome === "absent");
  const [verdict, setVerdict] = useState(result?.verdict);
  return (
    <FormDialog
      title={m.adm_result_title({ step: stepName(step), name: child.name })}
      submit={submit}
      send={async (_, form) => {
        const note = text(form, "note");
        const body: NewStepResult = {
          outcome: absent ? "absent" : "done",
          ...(note ? { note } : {}),
          ...(result ? { replaces: result.id } : {}),
        };
        if (!absent && marked) body.mark = Number(text(form, "mark").replace(",", "."));
        if (!absent && !marked) {
          if (!verdict) throw new FormError(m.adm_result_verdict_pick());
          body.verdict = verdict;
        }
        return stepsApi.record(unit, child.id, step, body);
      }}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <Field label={m.adm_result_outcome()}>
            <ChoiceGroup
              className="grid grid-cols-2 gap-2"
              value={absent ? "absent" : "done"}
              onValueChange={(value) => {
                changed();
                setAbsent(value === "absent");
              }}
            >
              <ChoiceItem value="done">{m.adm_result_came()}</ChoiceItem>
              <ChoiceItem value="absent">{m.adm_result_absent()}</ChoiceItem>
            </ChoiceGroup>
          </Field>
          {absent && <p className="text-sm text-muted-foreground">{m.adm_result_absent_hint()}</p>}
          {!absent && marked && (
            <Field label={m.adm_result_mark()} error={errors.mark}>
              <Input
                name="mark"
                required
                inputMode="decimal"
                maxLength={6}
                className="max-w-40"
                pattern="100([.,]0{1,2})?|[0-9]{1,2}([.,][0-9]{1,2})?"
                title={m.adm_result_mark_bad()}
                defaultValue={result?.mark?.toString().replace(".", ",")}
              />
            </Field>
          )}
          {!absent && !marked && (
            <Field label={m.adm_result()}>
              <ChoiceGroup
                value={verdict ?? ""}
                onValueChange={(value) => {
                  changed();
                  setVerdict(value as typeof verdict);
                }}
              >
                {Object.entries(verdicts).map(([value, label]) => (
                  <ChoiceItem key={value} value={value}>
                    {label()}
                  </ChoiceItem>
                ))}
              </ChoiceGroup>
            </Field>
          )}
          <Field
            label={m.adm_result_note()}
            optional
            hint={m.adm_result_note_hint()}
            error={errors.note}
          >
            <Textarea name="note" maxLength={1000} rows={3} defaultValue={result?.note} />
          </Field>
        </>
      )}
    </FormDialog>
  );
}
