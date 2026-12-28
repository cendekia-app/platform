import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";

/** The number of the school's own decision letter, never a sentence about a child. */
export function ReferenceField({
  name,
  label,
  defaultValue,
  error,
}: {
  name: string;
  label: string;
  defaultValue?: string;
  error?: string;
}) {
  return (
    <Field label={label} hint={m.roll_reference_hint()} error={error}>
      <Input
        name={name}
        required
        maxLength={100}
        pattern="[A-Za-z0-9][A-Za-z0-9 _.:\/\-]*"
        title={m.roll_reference_format()}
        defaultValue={defaultValue}
      />
    </Field>
  );
}
