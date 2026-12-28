import type { ExamResultForm } from "@cendekia/api-client/exam";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Select } from "@cendekia/ui/components/select";

export type BookKind = ExamResultForm["kind"];

/** How marks from elsewhere count in the grade book: over one topic or the semester, and how heavy (field `weight`). */
export function BookFields({
  kind,
  error,
  onKind,
}: {
  kind: BookKind;
  /** What is wrong with the weight. */
  error: string | undefined;
  onKind: (kind: BookKind) => void;
}) {
  return (
    <div className="grid gap-5 sm:grid-cols-2">
      <Field label={m.grd_plan_kind()}>
        <Select
          value={kind}
          onValueChange={(value) => onKind(value as BookKind)}
          options={[
            { value: "topic", label: m.grd_plan_kind_topic() },
            { value: "semester", label: m.grd_plan_kind_semester() },
          ]}
        />
      </Field>
      <Field label={m.grd_plan_weight()} hint={m.exm_weight_hint()} error={error}>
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
  );
}
