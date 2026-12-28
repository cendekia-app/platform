import type { ExamResultsSent, ExamSitting } from "@cendekia/api-client/exam";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { useState } from "react";

import { AskDialog } from "~/components/forms/ask-dialog";
import { BookFields, type BookKind } from "~/components/forms/book-fields";
import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { examApi } from "../hooks/exam-api";
import { topicsOf } from "../model/paper";

/** Puts the marks of a class in the grade book as one assessment; sending again only updates its scores. */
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
  const title = sitting.paper.title.slice(0, 60);
  const topic = topicsOf(sitting.paper.items).join(", ").slice(0, 200);
  if (sitting.sentAt)
    return (
      <AskDialog
        title={m.exm_send_again()}
        about={m.exm_send_again_about()}
        action={m.exm_send_again()}
        send={() => examApi.send(unit, sitting, { kind, title, topic, weight: 1 })}
        onDone={onSent}
        onClose={onClose}
      />
    );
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
            <Input name="title" required maxLength={60} pattern=".*\S.*" defaultValue={title} />
          </Field>
          <Field label={m.grd_plan_topic()} hint={m.grd_plan_topic_hint()} error={errors.topic}>
            <Input name="topic" required maxLength={200} pattern=".*\S.*" defaultValue={topic} />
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
