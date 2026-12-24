import type { AssignmentText } from "@cendekia/api-client/learning";
import { formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useState, type ReactNode } from "react";

import { Check } from "~/components/forms/check";
import { FormSheet } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";
import { addDays } from "~/lib/week";

type Props<T> = {
  title: string;
  submit: string;
  /** What the form starts from; empty for a new assignment. */
  text?: AssignmentText;
  /** Fields before the text, such as the classes that get it. */
  children?: (changed: () => void) => ReactNode;
  send: (key: string, text: AssignmentText) => Promise<T>;
  onSaved: (saved: T) => void;
  onClose: () => void;
};

/** The text and days of an assignment, to give it or to change it. */
export function AssignmentForm<T>({
  title,
  submit,
  text,
  children,
  send,
  onSaved,
  onClose,
}: Props<T>) {
  const [today] = useState(() => formatIsoDate(new Date()));
  const [givenOn, setGiven] = useState(text?.givenOn ?? today);
  const [dueOn, setDue] = useState(text?.dueOn ?? addDays(today, 7));
  const [scored, score] = useState(text?.scored ?? true);
  return (
    <FormSheet
      title={title}
      submit={submit}
      send={(key, form) =>
        send(key, {
          title: formText(form, "title"),
          topic: formText(form, "topic"),
          instructions: formText(form, "instructions"),
          givenOn,
          dueOn,
          scored,
        })
      }
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          {children?.(changed)}
          <Field label={m.lrn_work_title()} error={errors.title}>
            <Input
              name="title"
              required
              maxLength={60}
              pattern=".*\S.*"
              placeholder={m.lrn_work_title_example()}
              defaultValue={text?.title}
            />
          </Field>
          <Field label={m.grd_plan_topic()} hint={m.grd_plan_topic_hint()} error={errors.topic}>
            <Input
              name="topic"
              required
              maxLength={200}
              pattern=".*\S.*"
              defaultValue={text?.topic}
            />
          </Field>
          <Field label={m.lrn_instructions()} error={errors.instructions}>
            <Textarea name="instructions" maxLength={4000} defaultValue={text?.instructions} />
          </Field>
          <div className="grid gap-5 sm:grid-cols-2">
            <Field label={m.lrn_given_on()} error={errors.givenOn}>
              <DatePicker
                value={givenOn}
                onChange={(day) => {
                  changed();
                  setGiven(day);
                  if (dueOn < day) setDue(day);
                }}
              />
            </Field>
            <Field label={m.lrn_due_on()} error={errors.dueOn}>
              <DatePicker
                value={dueOn}
                onChange={(day) => {
                  changed();
                  setDue(day);
                }}
              />
            </Field>
          </div>
          <Check
            label={m.lrn_scored()}
            checked={scored}
            onChange={(on) => {
              changed();
              score(on);
            }}
          />
        </>
      )}
    </FormSheet>
  );
}
