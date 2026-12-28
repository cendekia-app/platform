import type { BiodataField } from "@cendekia/api-client/people";
import { m } from "@cendekia/i18n/messages";
import { Checkbox } from "@cendekia/ui/components/checkbox";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Select } from "@cendekia/ui/components/select";
import { Textarea } from "@cendekia/ui/components/textarea";
import type { ReactNode } from "react";

import { agreementOf, type AnswerPart, labelOf, noAnswer } from "~/lib/biodata";

import type { FormErrors } from "./form-sheet";

/** The questions of one part. The server owns them, so this only knows how each kind of answer is written. */
export function AnswerFields({
  part,
  errors,
  changed,
  complete,
}: {
  part: Pick<AnswerPart, "key" | "fields" | "answers" | "needsAgreement" | "agreed">;
  errors: FormErrors;
  changed: () => void;
  /** A required question needs its answer now. Without it a form may be saved half filled. */
  complete?: boolean;
}) {
  return (
    <div className="grid gap-4 sm:grid-cols-2">
      {part.fields.map((field) => (
        <Field
          key={field.key}
          label={labelOf(field)}
          optional={field.required === false}
          hint={field.hint}
          error={errors[field.key]}
          className={field.kind === "text" ? "sm:col-span-2" : undefined}
        >
          {control(
            field,
            part.answers.find(({ key }) => key === field.key)?.value,
            changed,
            complete && field.required,
          )}
        </Field>
      ))}
      {part.needsAgreement && (
        <label className="flex min-h-11 cursor-pointer items-start gap-2.5 rounded-lg bg-subtle px-4 py-3 text-sm sm:col-span-2">
          <Checkbox
            name="agreed"
            className="mt-0.5"
            defaultChecked={part.agreed}
            onCheckedChange={changed}
          />
          {agreementOf(part.key)}
        </label>
      )}
    </div>
  );
}

function control(
  field: BiodataField,
  value: string | undefined,
  changed: () => void,
  required = false,
): ReactNode {
  const { key: name, kind, min, max } = field;
  switch (kind) {
    case "choice":
      return (
        <Select
          name={name}
          required={required}
          defaultValue={value ?? (required ? undefined : noAnswer)}
          placeholder={m.bio_no_answer()}
          onValueChange={changed}
          options={[
            ...(required ? [] : [{ value: noAnswer, label: m.bio_no_answer() }]),
            ...field.choices.map((choice) => ({ value: choice.key, label: labelOf(choice) })),
          ]}
        />
      );
    case "date":
      return <DatePicker name={name} required={required} defaultValue={value} onChange={changed} />;
    case "text":
      return <Textarea name={name} required={required} defaultValue={value} maxLength={max} />;
    case "number":
      return (
        <Input
          name={name}
          required={required}
          type="number"
          inputMode="numeric"
          min={min}
          max={max}
          step={1}
          defaultValue={value}
          title={m.bio_number({ min, max })}
        />
      );
    case "digits":
      return (
        <Input
          name={name}
          inputMode="numeric"
          pattern={`[0-9]{${min},${max}}`}
          maxLength={max}
          defaultValue={value}
          title={min === max ? m.bio_digits({ count: max }) : m.bio_digits_range({ min, max })}
        />
      );
    case "phone":
      return (
        <Input
          name={name}
          type="tel"
          pattern="[+]?[0-9 .\-]{8,20}"
          maxLength={20}
          defaultValue={value}
          title={m.family_bad_phone()}
        />
      );
    default:
      return <Input name={name} required={required} defaultValue={value} maxLength={max} />;
  }
}
