import type { ExamPaper, ExamSitting } from "@cendekia/api-client/exam";
import { formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { useState } from "react";

import { FormError } from "~/api/errors";
import type { Lesson } from "~/api/lessons";
import { dayWithin } from "~/api/semesters";
import { FormDialog } from "~/components/forms/form-sheet";
import { useSemester } from "~/hooks/use-semester";

import { examApi } from "../hooks/exam-api";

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
  const { items: semesters, semester: current } = useSemester(unit, null);
  const classes = lessons.filter(({ subjectId }) => subjectId === paper.subjectId);
  const [teachingId, choose] = useState(
    (classes.find(({ grade }) => grade === paper.grade) ?? classes[0])?.id ?? "",
  );
  const [day, setDay] = useState<string>();
  const [today] = useState(() => formatIsoDate(new Date()));
  const heldOn = day ?? dayWithin(current, today);
  async function give(key: string) {
    const semester = semesters.find(
      ({ startsOn, endsOn }) => startsOn <= heldOn && heldOn <= endsOn,
    );
    if (!semester) throw new FormError(m.exm_give_no_semester());
    return examApi.addSitting(unit, key, paper.id, { teachingId, semesterId: semester.id, heldOn });
  }
  return (
    <FormDialog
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
                setDay(value);
              }}
            />
          </Field>
        </>
      )}
    </FormDialog>
  );
}
