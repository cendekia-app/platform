import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";

import { formText } from "~/lib/form-text";

import { FormDialog } from "./form-sheet";

/** Sends work back with a reason the other person will read. */
export function ReasonDialog<T>({
  title,
  about,
  action,
  example = m.grd_reason_example(),
  send,
  onDone,
  onClose,
}: {
  title: string;
  about: string;
  action: string;
  example?: string;
  /** `key` names this one command, for a write the server must not repeat. */
  send: (reason: string, key: string) => Promise<T>;
  onDone: (result: T) => void;
  onClose: () => void;
}) {
  return (
    <FormDialog
      title={title}
      description={about}
      submit={action}
      send={(key, form) => send(formText(form, "reason"), key)}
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
            placeholder={example}
          />
        </Field>
      )}
    </FormDialog>
  );
}
