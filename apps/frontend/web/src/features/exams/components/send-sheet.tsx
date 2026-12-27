import type { ExamResultForm, ExamResultsSent, ExamSitting } from "@cendekia/api-client/exam";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Select } from "@cendekia/ui/components/select";
import { useState } from "react";

import { AskDialog } from "~/components/forms/ask-dialog";
import { FormSheet } from "~/components/forms/form-sheet";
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
  const [kind, setKind] = useState<ExamResultForm["kind"]>("topic");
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
    <FormSheet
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
          <div className="grid gap-5 sm:grid-cols-2">
            <Field label={m.grd_plan_kind()}>
              <Select
                value={kind}
                onValueChange={(value) => {
                  changed();
                  setKind(value as ExamResultForm["kind"]);
                }}
                options={[
                  { value: "topic", label: m.grd_plan_kind_topic() },
                  { value: "semester", label: m.grd_plan_kind_semester() },
                ]}
              />
            </Field>
            <Field label={m.grd_plan_weight()} hint={m.exm_weight_hint()} error={errors.weight}>
              <Input
                name="weight"
                required
                inputMode="numeric"
                maxLength={3}
                pattern="[1-9][0-9]?|100"
                title={m.grd_plan_weight_invalid()}
                className="tabular"
                defaultValue={1}
              />
            </Field>
          </div>
        </>
      )}
    </FormSheet>
  );
}
