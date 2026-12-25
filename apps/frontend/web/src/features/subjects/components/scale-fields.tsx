import type { Subject } from "@cendekia/api-client/academic";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Select } from "@cendekia/ui/components/select";

import type { FormErrors } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";
import { isScale, limited, type ScaleKey, scales } from "~/lib/grade-scales";

const none = "none";

/** Reads what `ScaleFields` holds, from the best grade down. */
export const limitsOf = (form: FormData, scale: ScaleKey) =>
  limited(scale).map((_, index) => Number(formText(form, `limit${index}`)));

/** The Cambridge or IB scale of a subject and the lowest score of each grade (0067 UX-001). */
export function ScaleFields({
  subject,
  scale,
  errors,
  onScale,
}: {
  subject?: Subject;
  scale: string;
  errors: FormErrors;
  onScale: (scale: string) => void;
}) {
  return (
    <>
      <Field label={m.sub_scale()} hint={m.sub_scale_hint()}>
        <Select
          value={scale || none}
          onValueChange={(next) => onScale(next === none ? "" : next)}
          options={[
            { value: none, label: m.sub_scale_none() },
            ...Object.entries(scales).map(([value, { name }]) => ({ value, label: name })),
          ]}
        />
      </Field>
      {isScale(scale) && (
        <fieldset key={scale} className="flex min-w-0 flex-col gap-3">
          <legend className="mb-1.5 text-sm font-medium">{m.sub_limits()}</legend>
          <p className="text-sm text-muted-foreground">
            {m.sub_limits_hint({ last: scales[scale].grades.at(-1)! })}
          </p>
          <div className="grid grid-cols-3 items-start gap-3 sm:grid-cols-5">
            {limited(scale).map((grade, index) => (
              <Field key={grade} label={grade} error={errors[`limit${index}`]}>
                <Input
                  name={`limit${index}`}
                  required
                  inputMode="numeric"
                  maxLength={3}
                  pattern="[1-9][0-9]?|100"
                  title={m.sub_limit_invalid()}
                  defaultValue={
                    (subject?.scale === scale ? subject.gradeLimits : scales[scale].usual)?.[index]
                  }
                />
              </Field>
            ))}
          </div>
        </fieldset>
      )}
    </>
  );
}
