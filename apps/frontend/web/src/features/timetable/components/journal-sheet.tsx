import type { JournalEntry, JournalForm, JournalLesson } from "@cendekia/api-client/academic";
import { formatDate, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { Field } from "@cendekia/ui/components/field";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useState } from "react";

import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { timetableApi } from "../hooks/timetable-api";

type Outcome = JournalForm["outcome"];
const outcomes: readonly Outcome[] = ["taught", "assignment", "cancelled"];
export const outcomeName = (outcome: Outcome) =>
  ({ taught: m.jrn_taught, assignment: m.jrn_assignment, cancelled: m.jrn_cancelled })[outcome]();

/** The subject, with the group of a divided class after it. */
export const subjectOf = ({ subjectName, groupName }: JournalLesson) =>
  groupName ? `${subjectName} · ${groupName}` : subjectName;

export const lessonHours = ({
  firstHour,
  lastHour,
}: Pick<JournalLesson, "firstHour" | "lastHour">) =>
  firstHour === lastHour
    ? m.tt_hour({ number: formatNumber(firstHour) })
    : m.jrn_hours({ from: formatNumber(firstHour), to: formatNumber(lastHour) });

/** The journal of one lesson. */
export function JournalSheet({
  unit,
  lesson,
  onSaved,
  onClose,
}: {
  unit: string;
  lesson: JournalLesson;
  onSaved: (saved: JournalEntry) => void;
  onClose: () => void;
}) {
  const { entry } = lesson;
  const [outcome, setOutcome] = useState<Outcome>(entry?.outcome ?? "taught");
  return (
    <FormDialog
      title={`${lesson.classGroupName} · ${subjectOf(lesson)}`}
      description={formatDate(new Date(`${lesson.day}T00:00:00Z`), { weekday: true })}
      submit={m.jrn_save()}
      send={(_, form) =>
        timetableApi.write(unit, lesson, {
          lastHour: lesson.lastHour,
          outcome,
          topic: formText(form, "topic"),
          note: formText(form, "note"),
        })
      }
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          {lesson.task && (
            <p className="wrap-anywhere whitespace-pre-line text-muted-foreground">
              {m.cv_assignment({ task: lesson.task })}
            </p>
          )}
          <Field label={m.jrn_outcome()}>
            <ChoiceGroup
              value={outcome}
              onValueChange={(next) => {
                changed();
                setOutcome(outcomes.find((o) => o === next) ?? "taught");
              }}
            >
              {outcomes.map((value) => (
                <ChoiceItem key={value} value={value}>
                  {outcomeName(value)}
                </ChoiceItem>
              ))}
            </ChoiceGroup>
          </Field>
          <Field
            label={outcome === "cancelled" ? m.jrn_reason() : m.jrn_topic()}
            error={errors.topic}
          >
            <Textarea
              name="topic"
              required
              minLength={3}
              maxLength={300}
              rows={3}
              defaultValue={entry?.topic}
            />
          </Field>
          <Field label={m.jrn_note()} hint={m.jrn_note_hint()} optional error={errors.note}>
            <Textarea name="note" maxLength={1000} rows={3} defaultValue={entry?.note} />
          </Field>
        </>
      )}
    </FormDialog>
  );
}
