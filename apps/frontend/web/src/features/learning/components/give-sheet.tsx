import type { AssignmentLine } from "@cendekia/api-client/learning";
import { formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { useState } from "react";

import { FormError } from "~/api/errors";
import type { Lesson } from "~/api/lessons";
import type { Semester } from "~/api/semesters";
import { CheckList } from "~/components/forms/check-list";

import { learningApi } from "../hooks/learning-api";
import { firstDays } from "../model/assignment-days";
import { AssignmentForm } from "./assignment-form";

/** Gives the same work to one or more classes; the semester follows from the day it is given. */
export function GiveSheet({
  unit,
  lessons,
  semesters,
  screens,
  onGiven,
  onClose,
}: {
  unit: string;
  lessons: readonly Lesson[];
  semesters: readonly Semester[];
  screens: boolean;
  onGiven: (lines: AssignmentLine[]) => void;
  onClose: () => void;
}) {
  const [teachingIds, choose] = useState<string[]>(() =>
    lessons.length === 1 ? lessons.map(({ id }) => id) : [],
  );
  const [days] = useState(() => firstDays(semesters, formatIsoDate(new Date())));
  const oneSubject = new Set(lessons.map(({ subjectId }) => subjectId)).size === 1;
  return (
    <AssignmentForm
      title={m.lrn_give()}
      submit={m.lrn_give()}
      text={days}
      screens={screens}
      send={async (key, text) => {
        if (!teachingIds.length) throw new FormError(m.lrn_give_no_class());
        const semester = semesters.find(
          ({ startsOn, endsOn }) => startsOn <= text.givenOn && text.givenOn <= endsOn,
        );
        if (!semester) throw new FormError(m.exm_give_no_semester());
        return learningApi.give(unit, key, { ...text, teachingIds, semesterId: semester.id });
      }}
      onSaved={onGiven}
      onClose={onClose}
    >
      {(changed) => (
        <CheckList
          label={m.exm_class()}
          options={lessons.map(({ id, subjectName, className }) => ({
            value: id,
            label: oneSubject ? className : m.lrn_lesson({ subject: subjectName, name: className }),
          }))}
          value={teachingIds}
          onChange={(ids) => {
            changed();
            choose(ids);
          }}
        />
      )}
    </AssignmentForm>
  );
}
