import type { JuzExam, StudentTahfizh } from "@cendekia/api-client/tahfizh";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Select } from "@cendekia/ui/components/select";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useState } from "react";

import { FormError } from "~/api/errors";
import { FormDialog } from "~/components/forms/form-sheet";
import { TapChoice } from "~/components/forms/tap-choice";
import { formText } from "~/lib/form-text";
import { addDays } from "~/lib/week";

import { tahfizhApi } from "../hooks/tahfizh-api";
import { daysBack } from "../model/passage";

type Result = "passed" | "failed";
const results: { value: Result; label: string }[] = [
  { value: "passed", label: m.hafalan_passed() },
  { value: "failed", label: m.hafalan_failed() },
];

/** Records a test of one or more juz in one sitting (0061 FR-006). */
export function ExamSheet({
  unit,
  pupil,
  onSaved,
  onClose,
}: {
  unit: string;
  pupil: StudentTahfizh;
  onSaved: (exam: JuzExam) => void;
  onClose: () => void;
}) {
  const [result, setResult] = useState<Result>();
  const { today } = pupil;
  const juz = pupil.juz.map((state) => ({
    value: String(state.juz),
    label: m.hafalan_juz_number({ number: formatNumber(state.juz) }),
  }));
  const send = (key: string, form: FormData) => {
    const number = (name: string) => Number(formText(form, name));
    if (!result) throw new FormError(m.thf_exam_result_needed());
    if (number("lastJuz") < number("firstJuz")) throw new FormError(m.thf_exam_backwards());
    return tahfizhApi.examine(unit, key, {
      studentId: pupil.studentId,
      firstJuz: number("firstJuz"),
      lastJuz: number("lastJuz"),
      heldOn: formText(form, "heldOn"),
      mark: number("mark"),
      passed: result === "passed",
      note: formText(form, "note"),
    });
  };
  return (
    <FormDialog
      title={m.thf_exam_record()}
      description={`${pupil.studentName}. ${m.thf_exam_hint()}`}
      submit={m.thf_exam_record()}
      send={send}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <div className="grid grid-cols-2 gap-3">
            <Field label={m.thf_exam_first()} error={errors.firstJuz}>
              <Select name="firstJuz" required options={juz} onValueChange={changed} />
            </Field>
            <Field label={m.thf_exam_last()} error={errors.lastJuz}>
              <Select name="lastJuz" required options={juz} onValueChange={changed} />
            </Field>
          </div>
          <Field label={m.thf_day()} error={errors.heldOn}>
            <DatePicker
              name="heldOn"
              required
              defaultValue={today}
              today={today}
              min={addDays(today, -daysBack)}
              max={today}
              onChange={changed}
            />
          </Field>
          <Field label={m.thf_exam_mark()} error={errors.mark}>
            <Input
              name="mark"
              type="number"
              inputMode="numeric"
              min={0}
              max={100}
              required
              title={m.thf_exam_mark_invalid()}
              className="w-28"
            />
          </Field>
          <TapChoice
            label={m.thf_exam_result()}
            options={results}
            value={result}
            onChange={(next) => {
              setResult(next);
              changed();
            }}
          />
          <Field label={m.thf_note()} hint={m.thf_note_hint()}>
            <Textarea name="note" maxLength={300} />
          </Field>
        </>
      )}
    </FormDialog>
  );
}
