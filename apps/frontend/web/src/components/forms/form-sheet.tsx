import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { DialogBody, DialogFooter } from "@cendekia/ui/components/dialog";
import { FormFrame, type Surface } from "@cendekia/ui/components/form-frame";
import { useFormCheck } from "@cendekia/ui/lib/use-form-check";
import { useId, useState, type ReactNode } from "react";

import { useCommand } from "./use-command";

export type FormErrors = Readonly<Record<string, string>>;

type FormProps<T> = {
  title: string;
  description?: string;
  submit: string;
  wide?: boolean;
  send: (key: string, form: FormData) => Promise<T>;
  onSaved: (saved: T) => void;
  onClose: () => void;
  /** The fields. Call `changed` when a control that is not a native input takes a new value. */
  children: (errors: FormErrors, changed: () => void) => ReactNode;
};

/** A short form or a decision, in a window in the middle of the screen. The usual choice. */
export function FormDialog<T>(props: FormProps<T>) {
  return <Form surface="dialog" {...props} />;
}

/** A form beside the list it belongs to, for work that keeps looking back at that list. */
export function FormSheet<T>(props: FormProps<T>) {
  return <Form surface="sheet" {...props} />;
}

/** One form: it checks itself, sends once per filled form, and says why a change was refused. */
function Form<T>({
  surface,
  title,
  description,
  submit,
  wide,
  send,
  onSaved,
  onClose,
  children,
}: FormProps<T> & { surface: Surface }) {
  const id = useId();
  const [touched, touch] = useState(false);
  const { errors, check, clear } = useFormCheck();
  const command = useCommand<FormData, T>({ send, done: onSaved });
  const changed = () => {
    touch(true);
    clear();
    command.changed();
  };
  return (
    <FormFrame {...{ surface, title, description, wide, touched, onClose }} busy={command.busy}>
      <DialogBody>
        <form
          id={id}
          autoComplete="off"
          noValidate
          onChange={changed}
          onSubmit={(event) => {
            event.preventDefault();
            if (check(event.currentTarget)) command.run(new FormData(event.currentTarget));
          }}
        >
          <fieldset disabled={command.busy} className="flex min-w-0 flex-col gap-5">
            {children(errors, changed)}
          </fieldset>
        </form>
        <Failure text={command.failure} />
      </DialogBody>
      <DialogFooter>
        <Button variant="ghost" disabled={command.busy} onClick={onClose}>
          {m.period_cancel()}
        </Button>
        <Button
          className="sm:ml-auto"
          variant="primary"
          type="submit"
          form={id}
          loading={command.busy}
        >
          {submit}
        </Button>
      </DialogFooter>
    </FormFrame>
  );
}

export function Failure({ text }: { text: string | undefined }) {
  return (
    text && (
      <p role="alert" className="mt-4 text-sm text-destructive-ink">
        {text}
      </p>
    )
  );
}
