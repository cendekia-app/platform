import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { Select } from "@cendekia/ui/components/select";

import { placesOf, type Lesson, type Place } from "../model/place";

/** The subject and level, from what the teacher teaches. */
export function PlaceFields({
  lessons,
  value,
  onChange,
}: {
  lessons: readonly Lesson[];
  value: Place;
  onChange: (place: Place) => void;
}) {
  const { subjects, gradesOf } = placesOf(lessons);
  return (
    <div className="grid gap-5 sm:grid-cols-2">
      <Field label={m.exm_subject()}>
        <Select
          value={value.subjectId}
          onValueChange={(subjectId) => {
            const grades = gradesOf(subjectId);
            const grade = grades.includes(value.grade) ? value.grade : (grades[0] ?? "");
            onChange({ subjectId, grade });
          }}
          options={subjects}
        />
      </Field>
      <Field label={m.exm_grade()}>
        <Select
          value={value.grade}
          onValueChange={(grade) => onChange({ ...value, grade })}
          options={gradesOf(value.subjectId).map((grade) => ({ value: grade, label: grade }))}
        />
      </Field>
    </div>
  );
}
