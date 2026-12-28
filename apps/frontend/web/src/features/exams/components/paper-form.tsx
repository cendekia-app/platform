import type { ExamPaper, ExamPaperForm } from "@cendekia/api-client/exam";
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

/** The heading of an exam. The subject and level are fixed once it holds questions. */
export function PaperForm({
  lessons,
  paper,
  send,
  onSaved,
  onClose,
}: {
  lessons: readonly Lesson[];
  paper?: ExamPaper;
  send: (key: string, form: ExamPaperForm) => Promise<ExamPaper>;
  onSaved: (paper: ExamPaper) => void;
  onClose: () => void;
}) {
  const [place, setPlace] = useState(
    paper ? { subjectId: paper.subjectId, grade: paper.grade } : firstPlace(lessons),
  );
  const [shared, share] = useState(paper?.shared ?? false);
  return (
    <FormDialog
      title={paper ? m.exm_paper_edit() : m.exm_paper_add()}
      submit={paper ? m.exm_paper_save() : m.exm_paper_add()}
      send={(key, form) =>
        send(key, {
          ...place,
          shared,
          title: formText(form, "title"),
          minutes: Number(formText(form, "minutes")),
          instructions: formText(form, "instructions"),
        })
      }
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <Field label={m.exm_paper_title()} error={errors.title}>
            <Input
              name="title"
              required
              maxLength={120}
              pattern=".*\S.*"
              placeholder={m.exm_paper_title_example()}
              defaultValue={paper?.title}
            />
          </Field>
          {!paper?.items.length && (
            <PlaceFields
              lessons={lessons}
              value={place}
              onChange={(next) => {
                changed();
                setPlace(next);
              }}
            />
          )}
          <Field label={m.exm_minutes()} hint={m.exm_minutes_hint()} error={errors.minutes}>
            <Input
              name="minutes"
              required
              inputMode="numeric"
              maxLength={3}
              pattern="[5-9]|[1-9][0-9]|[12][0-9][0-9]|300"
              title={m.exm_minutes_invalid()}
              className="max-w-28 tabular"
              defaultValue={paper?.minutes ?? 60}
            />
          </Field>
          <Field label={m.exm_instructions()}>
            <Textarea
              name="instructions"
              maxLength={2000}
              defaultValue={paper?.instructions ?? m.exm_instructions_usual()}
            />
          </Field>
          <Check
            label={m.exm_paper_share()}
            checked={shared}
            onChange={(value) => {
              changed();
              share(value);
            }}
          />
        </>
      )}
    </FormDialog>
  );
}
