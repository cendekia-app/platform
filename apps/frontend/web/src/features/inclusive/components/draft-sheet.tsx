import type { PlanPupil, StudentPlan } from "@cendekia/api-client/inclusive";
import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { SearchSelect } from "@cendekia/ui/components/search-select";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useState } from "react";

import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";
import { addDays } from "~/lib/week";

import { inclusiveApi } from "../hooks/inclusive-api";
import { draftOf, longestDays, startOf } from "../model/draft";
import { GoalFields, HelpFields } from "./draft-rows";

type Subject =
  /** Who may get a first plan. */
  | { pupils: readonly PlanPupil[] }
  /** Whose plan this is, with the draft that changes or the plan in use that is copied. */
  | { student: { id: string; name: string }; draft?: StudentPlan; used?: StudentPlan };

/** Writes a learning plan. It stays a draft until the support teacher shows it to the guardians (0064 FR-003). */
export function DraftSheet({
  unit,
  today,
  onSaved,
  onClose,
  ...subject
}: {
  unit: string;
  today: string;
  onSaved: (student: string) => void;
  onClose: () => void;
} & Subject) {
  const known = "student" in subject ? subject : undefined;
  const [start] = useState(() => startOf(today, known?.draft, known?.used));
  const [goals, setGoals] = useState(start.goals);
  const [helps, setHelps] = useState(start.helps);
  const [begins, setBegins] = useState(start.begins);
  return (
    <FormDialog
      wide
      title={known?.draft ? m.inc_change() : m.inc_new()}
      description={known?.student.name ?? m.inc_new_hint()}
      submit={m.inc_save()}
      send={async (_, form) => {
        const student = known?.student.id ?? formText(form, "studentId");
        const draft = draftOf(form, goals, helps);
        await inclusiveApi.save(unit, student, known?.draft?.version ?? 0, draft);
        return student;
      }}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          {"pupils" in subject && (
            <Field label={m.lvo_pupil()} error={errors.studentId}>
              <SearchSelect
                name="studentId"
                required
                placeholder={m.inc_pick_pupil()}
                onValueChange={changed}
                options={subject.pupils.map(({ studentId, studentName, className }) => ({
                  value: studentId,
                  label: studentName,
                  hint: className,
                }))}
              />
            </Field>
          )}
          <Field label={m.lpl_assessed()} hint={m.inc_assessed_hint()} error={errors.assessedOn}>
            <DatePicker
              name="assessedOn"
              required
              defaultValue={start.assessedOn}
              today={today}
              max={today}
              onChange={changed}
            />
          </Field>
          <Field label={m.lpl_strengths()} error={errors.strengths}>
            <Textarea
              name="strengths"
              maxLength={1000}
              placeholder={m.inc_strengths_example()}
              defaultValue={start.strengths}
            />
          </Field>
          <Field label={m.lpl_barriers()} hint={m.inc_barriers_hint()} error={errors.barriers}>
            <Textarea
              name="barriers"
              maxLength={1000}
              placeholder={m.inc_barriers_example()}
              defaultValue={start.barriers}
            />
          </Field>
          <Field label={m.lpl_needs()} error={errors.needs}>
            <Textarea
              name="needs"
              maxLength={1000}
              placeholder={m.inc_needs_example()}
              defaultValue={start.needs}
            />
          </Field>
          <GoalFields
            rows={goals}
            onChange={(next) => {
              setGoals(next);
              changed();
            }}
          />
          <HelpFields
            rows={helps}
            onChange={(next) => {
              setHelps(next);
              changed();
            }}
          />
          <div className="grid gap-5 sm:grid-cols-2">
            <Field label={m.lpl_begins()} error={errors.begins}>
              <DatePicker
                name="begins"
                required
                defaultValue={start.begins}
                today={today}
                onChange={(day) => {
                  setBegins(day);
                  changed();
                }}
              />
            </Field>
            <Field label={m.lpl_review()} error={errors.review}>
              <DatePicker
                name="review"
                required
                defaultValue={start.review}
                today={today}
                min={addDays(begins, 1)}
                max={addDays(begins, longestDays)}
                onChange={changed}
              />
            </Field>
          </div>
        </>
      )}
    </FormDialog>
  );
}
