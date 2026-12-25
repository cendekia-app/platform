import type { BiodataField } from "@cendekia/api-client/people";
import { m } from "@cendekia/i18n/messages";
import { Checkbox } from "@cendekia/ui/components/checkbox";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Select } from "@cendekia/ui/components/select";
import { Textarea } from "@cendekia/ui/components/textarea";
import type { ReactNode } from "react";

import { type AnswerPart, labelOf, noAnswer } from "~/lib/biodata";

import type { FormErrors } from "./form-sheet";

/** The questions of one part. The server owns them, so this only knows how each kind of answer is written. */
export function AnswerFields({
  part,
  errors,
  changed,
}: {
  part: AnswerPart;
  errors: FormErrors;
  changed: () => void;
}) {
  return (
    <div className="grid gap-4 sm:grid-cols-2">
      {part.fields.map((field) => (
        <Field
          key={field.key}
          label={labelOf(field)}
          optional={field.required === false}
          error={errors[field.key]}
          className={field.kind === "text" ? "sm:col-span-2" : undefined}
        >
          {control(field, part.answers.find(({ key }) => key === field.key)?.value, changed)}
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
          {part.key === "support" ? m.adm_agree_support() : m.adm_agree_health()}
        </label>
      )}
    </div>
  );
}

function control(field: BiodataField, value: string | undefined, changed: () => void): ReactNode {
  const { key: name, kind, min, max } = field;
  switch (kind) {
    case "choice":
      return (
        <Select
          name={name}
          defaultValue={value ?? noAnswer}
          onValueChange={changed}
          options={[
            { value: noAnswer, label: m.bio_no_answer() },
            ...field.choices.map((choice) => ({ value: choice.key, label: labelOf(choice) })),
          ]}
        />
      );
    case "date":
      return <DatePicker name={name} defaultValue={value} onChange={changed} />;
    case "text":
      return <Textarea name={name} defaultValue={value} maxLength={max} />;
    case "number":
      return (
        <Input
          name={name}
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
      return <Input name={name} defaultValue={value} maxLength={max} />;
  }
}
