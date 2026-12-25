import type { ExamPaper, ExamSitting } from "@cendekia/api-client/exam";
import { formatDate, formatIsoDate, type TimeZone } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { Field } from "@cendekia/ui/components/field";
import { useState } from "react";

import { FormError } from "~/api/errors";
import type { Lesson } from "~/api/lessons";
import { dayWithin } from "~/api/semesters";
import { type FormStep, StepDialog } from "~/components/forms/step-dialog";
import { useSemester } from "~/hooks/use-semester";

import { examApi } from "../hooks/exam-api";
import { closing, firstWhen, fits, toArrangement, whenOf, type When } from "../model/arrangement";
import { GuardFields, guards, WhenFields } from "./when-fields";

type Shared = {
  unit: string;
  zone: TimeZone;
  /** Whether pupils may take exams on screen. */
  screens: boolean;
  /** Whether the school uses Safe Exam Browser. */
  locks: boolean;
  onSaved: (sitting: ExamSitting) => void;
  onClose: () => void;
};

/** The time of an exam, and on screen also how it is guarded. */
function whenSteps({
  unit,
  when,
  minutes,
  screens,
  locks,
  zone,
  onChange,
}: Pick<Shared, "unit" | "screens" | "locks" | "zone"> & {
  when: When;
  minutes: number;
  onChange: (when: When) => void;
}): FormStep[] {
  const change = (changed: () => void) => (next: When) => {
    changed();
    onChange(next);
  };
  const time: FormStep = {
    key: "when",
    label: m.exm_when(),
    fields: (errors, changed) => (
      <WhenFields {...{ when, minutes, screens, errors }} onChange={change(changed)} />
    ),
    missing: () =>
      fits(toArrangement(when, minutes, zone), minutes)
        ? undefined
        : m.exm_hours_short({ count: minutes }),
  };
  if (!when.onScreen) return [time];
  return [
    time,
    {
      key: "guard",
      label: m.exm_guard(),
      fields: (_, changed) => <GuardFields {...{ unit, when, locks }} onChange={change(changed)} />,
    },
  ];
}

function whenLines(when: When, minutes: number) {
  const day = (iso: string) => formatDate(new Date(iso));
  if (!when.onScreen) return [{ label: m.exm_held_on(), value: day(when.day) }];
  const end = closing(when, minutes);
  return [
    { label: m.exm_opens(), value: `${day(when.day)}, ${when.opens}` },
    { label: m.exm_closes(), value: `${day(end.day)}, ${end.clock}` },
    { label: m.exm_guard(), value: guards[when.guard]() },
    { label: m.exm_shuffled(), value: when.shuffled ? m.exm_yes() : m.exm_no() },
  ];
}

/** Gives the exam to one class; the semester follows from its day. */
export function SittingForm({
  unit,
  zone,
  screens,
  locks,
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
      ...toArrangement(when, paper.minutes, zone),
    });
  }
  const chosenClass = classes.find(({ id }) => id === teachingId)?.className;
  return (
    <StepDialog
      title={m.exm_give()}
      submit={m.exm_give()}
      steps={[
        {
          key: "class",
          label: m.exm_class(),
          fields: (_, changed) => (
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
          ),
        },
        ...whenSteps({
          unit,
          when,
          screens,
          locks,
          zone,
          minutes: paper.minutes,
          onChange: setWhen,
        }),
      ]}
      review={() => [
        { label: m.exm_class(), value: chosenClass },
        ...whenLines(when, paper.minutes),
      ]}
      send={give}
      onSaved={onSaved}
      onClose={onClose}
    />
  );
}

/** Moves the exam of a class, or changes between paper and screen, until the first pupil starts. */
export function ArrangeForm({
  unit,
  zone,
  screens,
  locks,
  sitting,
  onSaved,
  onClose,
}: Shared & { sitting: ExamSitting }) {
  const [when, setWhen] = useState(() => whenOf(sitting, zone));
  const { minutes } = sitting.paper;
  return (
    <StepDialog
      title={m.exm_arrange()}
      submit={m.exm_arrange_save()}
      steps={whenSteps({ unit, when, screens, locks, zone, minutes, onChange: setWhen })}
      review={() => whenLines(when, minutes)}
      send={async () => examApi.arrange(unit, sitting, toArrangement(when, minutes, zone))}
      onSaved={onSaved}
      onClose={onClose}
    />
  );
}
