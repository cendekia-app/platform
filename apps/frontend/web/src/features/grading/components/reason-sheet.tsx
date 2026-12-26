import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";

import { FormSheet } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

/** Sends work back with a reason the other person will read. */
export function ReasonSheet<T>({
  title,
  about,
  action,
  send,
  onDone,
  onClose,
}: {
  title: string;
  about: string;
  action: string;
  send: (reason: string) => Promise<T>;
  onDone: (result: T) => void;
  onClose: () => void;
}) {
  return (
    <FormSheet
      title={title}
      description={about}
      submit={action}
      send={(_, form) => send(formText(form, "reason"))}
      onSaved={onDone}
      onClose={onClose}
    >
      {(errors) => (
        <Field label={m.grd_reason()} error={errors.reason}>
          <Input
            name="reason"
            required
            minLength={5}
            maxLength={300}
            pattern=".*\S.*\S.*\S.*\S.*\S.*"
            title={m.grd_reason_invalid()}
            placeholder={m.grd_reason_example()}
          />
        </Field>
      )}
    </FormSheet>
  );
}
