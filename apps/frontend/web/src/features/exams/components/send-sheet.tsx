import type { ExamResultsSent, ExamSitting } from "@cendekia/api-client/exam";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { useState } from "react";

import { BookFields, type BookKind } from "~/components/forms/book-fields";
import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { examApi } from "../hooks/exam-api";
import { topicsOf } from "../model/paper";

/** Puts the marks of a class in the grade book as one assessment; sending again updates the same one. */
export function SendSheet({
  unit,
  sitting,
  onSent,
  onClose,
}: {
  unit: string;
  sitting: ExamSitting;
  onSent: (sent: ExamResultsSent) => void;
  onClose: () => void;
}) {
  const [kind, setKind] = useState<BookKind>("topic");
  return (
    <FormDialog
      title={m.exm_send()}
      description={m.exm_send_about()}
      submit={m.exm_send()}
      send={(_, form) =>
        examApi.send(unit, sitting, {
          kind,
          title: formText(form, "title"),
          topic: formText(form, "topic"),
          weight: Number(formText(form, "weight")),
        })
      }
      onSaved={onSent}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <Field label={m.grd_plan_title()} error={errors.title}>
            <Input
              name="title"
              required
              maxLength={60}
              pattern=".*\S.*"
              defaultValue={sitting.paper.title.slice(0, 60)}
            />
          </Field>
          <Field label={m.grd_plan_topic()} hint={m.grd_plan_topic_hint()} error={errors.topic}>
            <Input
              name="topic"
              required
              maxLength={200}
              pattern=".*\S.*"
              defaultValue={topicsOf(sitting.paper.items).join(", ").slice(0, 200)}
            />
          </Field>
          <BookFields
            kind={kind}
            error={errors.weight}
            onKind={(value) => {
              changed();
              setKind(value);
            }}
          />
        </>
      )}
    </FormDialog>
  );
}
