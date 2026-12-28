import type { PlanPupil, StudentPlan } from "@cendekia/api-client/inclusive";
import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { SearchSelect } from "@cendekia/ui/components/search-select";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useQueryClient } from "@tanstack/react-query";
import { useState } from "react";

import { FormError, problemCode } from "~/api/errors";
import type { FormErrors } from "~/components/forms/form-sheet";
import { type FormStep, StepDialog } from "~/components/forms/step-dialog";
import { shortPlainDay } from "~/lib/day-text";
import { formText } from "~/lib/form-text";
import { addDays } from "~/lib/week";

import { inclusiveApi, keys } from "../hooks/inclusive-api";
import { draftOf, longestDays, type Start, startOf } from "../model/draft";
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
  const client = useQueryClient();
  const [original] = useState(known?.draft);
  const pupils = "pupils" in subject ? subject.pupils : undefined;
  const [start] = useState(() => startOf(today, known?.draft, known?.used));
  const [goals, setGoals] = useState(start.goals);
  const [helps, setHelps] = useState(start.helps);
  const [begins, setBegins] = useState(start.begins);
  const steps: FormStep[] = [
    {
      key: "needs",
      label: m.inc_step_needs(),
      fields: (errors, changed) => (
        <NeedFields {...{ today, start, errors, changed }} pupils={pupils} />
      ),
    },
    {
      key: "goals",
      label: m.lpl_goals(),
      fields: (_, changed) => (
        <GoalFields
          rows={goals}
          onChange={(next) => {
            setGoals(next);
            changed();
          }}
        />
      ),
    },
    {
      key: "helps",
      label: m.inc_step_helps(),
      fields: (errors, changed) => (
        <>
          <HelpFields
            rows={helps}
            onChange={(next) => {
              setHelps(next);
              changed();
            }}
          />
          <PlanDays {...{ today, start, begins, errors, changed }} onBegins={setBegins} />
        </>
      ),
    },
  ];
  return (
    <StepDialog
      title={known?.draft ? m.inc_change() : m.inc_new()}
      description={known?.student.name ?? m.inc_new_hint()}
      submit={m.inc_save()}
      steps={steps}
      review={(form) => {
        const draft = draftOf(form, goals, helps);
        const pupil =
          known?.student.name ??
          pupils?.find(({ studentId }) => studentId === formText(form, "studentId"))?.studentName;
        return [
          { label: m.lvo_pupil(), value: pupil },
          { label: m.lpl_assessed(), value: shortPlainDay(draft.assessedOn) },
          { label: m.lpl_needs(), value: draft.needs || "–" },
          { label: m.lpl_goals(), value: draft.goals.map(({ aim }) => aim).join("; ") || "–" },
          {
            label: m.lpl_helps(),
            value: draft.accommodations.map(({ detail }) => detail).join("; ") || "–",
          },
          { label: m.lpl_begins(), value: shortPlainDay(draft.begins) },
          { label: m.lpl_review(), value: shortPlainDay(draft.review) },
        ];
      }}
      send={async (_, form) => {
        const student = known?.student.id ?? formText(form, "studentId");
        const draft = draftOf(form, goals, helps);
        try {
          await inclusiveApi.save(
            unit,
            student,
            original?.version ?? 0,
            original ? { ...draft, planId: original.id } : draft,
          );
        } catch (error) {
          if (problemCode(error) !== "version-conflict" && problemCode(error) !== "plan-moved-on")
            throw error;
          void client.invalidateQueries({ queryKey: keys.all(unit) });
          throw new FormError(m.inc_stale());
        }
        return student;
      }}
      onSaved={onSaved}
      onClose={onClose}
    />
  );
}

type Part = { today: string; start: Start; errors: FormErrors; changed: () => void };

function NeedFields({
  today,
  start,
  pupils,
  errors,
  changed,
}: Part & { pupils: readonly PlanPupil[] | undefined }) {
  return (
    <>
      {pupils && (
        <Field label={m.lvo_pupil()} error={errors.studentId}>
          <SearchSelect
            name="studentId"
            required
            placeholder={m.inc_pick_pupil()}
            onValueChange={changed}
            options={pupils.map(({ studentId, studentName, className }) => ({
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
    </>
  );
}

function PlanDays({
  today,
  start,
  begins,
  errors,
  changed,
  onBegins,
}: Part & { begins: string; onBegins: (day: string) => void }) {
  return (
    <div className="grid gap-5 sm:grid-cols-2">
      <Field label={m.lpl_begins()} error={errors.begins}>
        <DatePicker
          name="begins"
          required
          defaultValue={start.begins}
          today={today}
          onChange={(day) => {
            onBegins(day);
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
  );
}
