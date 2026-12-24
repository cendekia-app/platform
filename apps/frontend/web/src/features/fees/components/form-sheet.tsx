import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { useFormCheck } from "@cendekia/ui/lib/use-form-check";
import { useId, type ReactNode } from "react";

import { useCommand } from "../hooks/use-command";

type Errors = Readonly<Record<string, string>>;

/** One form in a sheet: it checks itself, sends once per filled form, and says why a change was refused. */
export function FormSheet<T>({
  title,
  description,
  submit,
  wide,
  send,
  onSaved,
  onClose,
  children,
}: {
  title: string;
  description?: string;
  submit: string;
  wide?: boolean;
  send: (key: string, form: FormData) => Promise<T>;
  onSaved: (saved: T) => void;
  onClose: () => void;
  /** The fields. Call `changed` when a control that is not a native input takes a new value. */
  children: (errors: Errors, changed: () => void) => ReactNode;
}) {
  const id = useId();
  const { errors, check, clear } = useFormCheck();
  const command = useCommand<FormData, T>({ send, done: onSaved });
  const changed = () => {
    clear();
    command.changed();
  };
  return (
    <Sheet open onOpenChange={(visible) => !visible && !command.busy && onClose()}>
      <SheetContent
        width={wide ? "lg" : "md"}
        {...(description ? {} : { "aria-describedby": undefined })}
      >
        <SheetHeader>
          <SheetTitle>{title}</SheetTitle>
          {description && <SheetDescription>{description}</SheetDescription>}
        </SheetHeader>
        <SheetBody>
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
        </SheetBody>
        <SheetFooter>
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
        </SheetFooter>
      </SheetContent>
    </Sheet>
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
