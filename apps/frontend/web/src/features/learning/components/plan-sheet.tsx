import type { LessonMaterial, LessonPlan, LessonPlanForm } from "@cendekia/api-client/learning";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useState } from "react";

import { firstPlace, type Lesson } from "~/api/lessons";
import { Check } from "~/components/forms/check";
import { FormDialog } from "~/components/forms/form-sheet";
import { PlaceFields } from "~/components/forms/place-fields";
import { formText } from "~/lib/form-text";

import { learningApi } from "../hooks/learning-api";
import { MaterialFields } from "./material-fields";

type Props = {
  unit: string;
  lessons: readonly Lesson[];
  /** Starts from this plan: to change an own one, or to copy one. */
  plan?: LessonPlan;
  copy?: boolean;
  /** Fixes the subject and level to the lesson the plan is for. */
  lesson?: Lesson;
  onSaved: (plan: LessonPlan, key: string) => Promise<void> | void;
  onClose: () => void;
};

/** Writes a lesson plan. Parts may stay empty; the plan then says that it is unfinished. */
export function PlanSheet({ unit, lessons, plan, copy, lesson, onSaved, onClose }: Props) {
  const [place, setPlace] = useState(() => {
    const { subjectId, grade } = lesson ?? plan ?? firstPlace(lessons);
    return { subjectId, grade };
  });
  const [materials, setMaterials] = useState<LessonMaterial[]>(plan?.materials ?? []);
  const [shared, share] = useState(!copy && (plan?.shared ?? false));
  const [archived, archive] = useState(!copy && (plan?.archived ?? false));
  const editing = plan && !copy;

  async function save(key: string, form: FormData) {
    const body: LessonPlanForm = {
      ...place,
      materials,
      shared,
      title: formText(form, "title"),
      meetings: Number(formText(form, "meetings")),
      goals: formText(form, "goals"),
      steps: formText(form, "steps"),
      assessment: formText(form, "assessment"),
    };
    const saved = editing
      ? await learningApi.savePlan(unit, plan, { ...body, archived })
      : await learningApi.addPlan(unit, key, body);
    await onSaved(saved, key);
  }

  return (
    <FormDialog
      wide
      title={editing ? m.lrn_plan_edit() : copy ? m.lrn_plan_copy() : m.lrn_plan_add()}
      submit={m.lrn_plan_save()}
      send={save}
      onSaved={() => undefined}
      onClose={onClose}
    >
      {(errors, changed) => {
        const after =
          <T,>(set: (value: T) => void) =>
          (value: T) => {
            changed();
            set(value);
          };
        return (
          <>
            {!lesson && <PlaceFields lessons={lessons} value={place} onChange={after(setPlace)} />}
            <div className="grid gap-5 sm:grid-cols-[1fr_10rem]">
              <Field label={m.lrn_title()} error={errors.title}>
                <Input
                  name="title"
                  required
                  maxLength={150}
                  pattern=".*\S.*"
                  placeholder={m.lrn_title_example()}
                  defaultValue={plan?.title}
                />
              </Field>
              <Field label={m.lrn_meetings()} error={errors.meetings}>
                <Input
                  name="meetings"
                  required
                  inputMode="numeric"
                  maxLength={2}
                  pattern="[1-9]|[1-3][0-9]|40"
                  title={m.lrn_meetings_invalid()}
                  className="tabular"
                  defaultValue={plan?.meetings ?? 1}
                />
              </Field>
            </div>
            <Field label={m.lrn_goals()} hint={m.lrn_goals_hint()}>
              <Textarea name="goals" maxLength={4000} defaultValue={plan?.goals} />
            </Field>
            <Field label={m.lrn_steps()} hint={m.lrn_steps_hint()}>
              <Textarea name="steps" rows={6} maxLength={10_000} defaultValue={plan?.steps} />
            </Field>
            <Field label={m.lrn_assessment()} hint={m.lrn_assessment_hint()}>
              <Textarea name="assessment" maxLength={4000} defaultValue={plan?.assessment} />
            </Field>
            <MaterialFields materials={materials} onChange={after(setMaterials)} />
            <Check label={m.exm_share()} checked={shared} onChange={after(share)} />
            {editing && (
              <Check label={m.lrn_archive()} checked={archived} onChange={after(archive)} />
            )}
          </>
        );
      }}
    </FormDialog>
  );
}
