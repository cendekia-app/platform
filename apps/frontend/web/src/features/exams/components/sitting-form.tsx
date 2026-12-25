import type { ExamPaper, ExamSitting } from "@cendekia/api-client/exam";
import { formatIsoDate, type TimeZone } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { Field } from "@cendekia/ui/components/field";
import { useState } from "react";

import { FormError } from "~/api/errors";
import type { Lesson } from "~/api/lessons";
import { dayWithin } from "~/api/semesters";
import { FormDialog } from "~/components/forms/form-sheet";
import { useSemester } from "~/hooks/use-semester";

import { examApi } from "../hooks/exam-api";
import { firstWhen, fits, toArrangement, whenOf, type When } from "../model/arrangement";
import { WhenFields } from "./when-fields";

type Shared = {
  unit: string;
  zone: TimeZone;
  /** Whether pupils may take exams on screen. */
  screens: boolean;
  onSaved: (sitting: ExamSitting) => void;
  onClose: () => void;
};

function arranged(when: When, minutes: number, zone: TimeZone) {
  const next = toArrangement(when, minutes, zone);
  if (!fits(next, minutes)) throw new FormError(m.exm_hours_short({ count: minutes }));
  return next;
}

/** Gives the exam to one class; the semester follows from its day. */
export function SittingForm({
  unit,
  zone,
  screens,
  paper,
  lessons,
  onSaved,
  onClose,
}: Shared & { paper: ExamPaper; lessons: readonly Lesson[] }) {
  const { items: semesters, semester: current } = useSemester(unit, null);
  const classes = lessons.filter(({ subjectId }) => subjectId === paper.subjectId);
  const [teachingId, choose] = useState(
    (classes.find(({ grade }) => grade === paper.grade) ?? classes[0])?.id ?? "",
  );
  const [chosen, setWhen] = useState<When>();
  const [today] = useState(() => formatIsoDate(new Date(), { timeZone: zone }));
  const when = chosen ?? firstWhen(dayWithin(current, today));
  async function give(key: string) {
    const semester = semesters.find(
      ({ startsOn, endsOn }) => startsOn <= when.day && when.day <= endsOn,
    );
    if (!semester) throw new FormError(m.exm_give_no_semester());
    return examApi.addSitting(unit, key, paper.id, {
      teachingId,
      semesterId: semester.id,
      ...arranged(when, paper.minutes, zone),
    });
  }
  return (
    <FormDialog
      title={m.exm_give()}
      submit={m.exm_give()}
      send={give}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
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
          <WhenFields
            {...{ when, screens, errors }}
            minutes={paper.minutes}
            onChange={(next) => {
              changed();
              setWhen(next);
            }}
          />
        </>
      )}
    </FormDialog>
  );
}

/** Moves the exam of a class, or changes between paper and screen, until the first pupil starts. */
export function ArrangeForm({
  unit,
  zone,
  screens,
  sitting,
  onSaved,
  onClose,
}: Shared & { sitting: ExamSitting }) {
  const [when, setWhen] = useState(() => whenOf(sitting, zone));
  const { minutes } = sitting.paper;
  return (
    <FormDialog
      title={m.exm_arrange()}
      submit={m.exm_arrange_save()}
      send={async () => examApi.arrange(unit, sitting, arranged(when, minutes, zone))}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <WhenFields
          {...{ when, minutes, screens, errors }}
          onChange={(next) => {
            changed();
            setWhen(next);
          }}
        />
      )}
    </FormDialog>
  );
}
