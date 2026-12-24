import type { ExamPaper, ExamSitting } from "@cendekia/api-client/exam";
import { formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { useState } from "react";

import { FormError } from "~/api/errors";
import { FormSheet } from "~/components/forms/form-sheet";
import { useSemester } from "~/hooks/use-semester";

import { examApi } from "../hooks/exam-api";
import type { Lesson } from "../model/place";

/** Gives the exam to one class on a day; the semester follows from that day. */
export function SittingForm({
  unit,
  paper,
  lessons,
  onSaved,
  onClose,
}: {
  unit: string;
  paper: ExamPaper;
  lessons: readonly Lesson[];
  onSaved: (sitting: ExamSitting) => void;
  onClose: () => void;
}) {
  const semesters = useSemester(unit, null);
  const classes = lessons.filter(({ subjectId }) => subjectId === paper.subjectId);
  const [teachingId, choose] = useState(
    (classes.find(({ grade }) => grade === paper.grade) ?? classes[0])?.id ?? "",
  );
  const [heldOn, setHeldOn] = useState(() => formatIsoDate(new Date()));
  async function give(key: string) {
    const semester = semesters.items.find(
      ({ startsOn, endsOn }) => startsOn <= heldOn && heldOn <= endsOn,
    );
    if (!semester) throw new FormError(m.exm_give_no_semester());
    return examApi.addSitting(unit, key, paper.id, { teachingId, semesterId: semester.id, heldOn });
  }
  return (
    <FormSheet
      title={m.exm_give()}
      submit={m.exm_give()}
      send={give}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(_, changed) => (
        <>
          <Field label={m.exm_class()}>
            <ChoiceGroup
              value={teachingId}
              onValueChange={(value) => {
                changed();
                choose(value);
              }}
            >
              {classes.map(({ id, className }) => (
                <ChoiceItem key={id} value={id}>
                  {className}
                </ChoiceItem>
              ))}
            </ChoiceGroup>
          </Field>
          <Field label={m.exm_held_on()}>
            <DatePicker
              value={heldOn}
              onChange={(value) => {
                changed();
                setHeldOn(value);
              }}
            />
          </Field>
        </>
      )}
    </FormSheet>
  );
}
