import { ApiError } from "@cendekia/api-client";
import { m } from "@cendekia/i18n/messages";
import {
  AlertDialog,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@cendekia/ui/components/alert-dialog";
import { Button } from "@cendekia/ui/components/button";
import { DialogBody, DialogFooter } from "@cendekia/ui/components/dialog";
import { FormFrame } from "@cendekia/ui/components/form-frame";
import { Notice } from "@cendekia/ui/components/notice";
import { useFormCheck } from "@cendekia/ui/lib/use-form-check";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { type ReactNode, useId, useRef, useState } from "react";
import { toast } from "sonner";

import { changeError } from "~/lib/console-api";

export type FormErrors = Readonly<Record<string, string>>;

/** The trimmed text of a field; undefined when it was left empty. */
export function text(form: FormData, name: string) {
  const value = form.get(name);
  return typeof value === "string" ? value.trim() || undefined : undefined;
}

/**
 * One form in a window over the page: it checks the fields, sends once, says what the server refused and closes when saved.
 * Sending the same content again repeats the same idempotency key, so a dropped answer never saves it twice.
 */
export function FormDialog({
  title,
  description,
  submit = m.console_save(),
  saved = m.prepaid_saved(),
  confirm,
  send,
  onClose,
  children,
}: {
  title: string;
  description?: string;
  submit?: string;
  saved?: string;
  /** A last look before sending, for a record that cannot be taken back: one sentence on what will be recorded. */
  confirm?: (form: FormData) => string;
  send: (form: FormData, key: string) => Promise<unknown>;
  onClose: () => void;
  children: (errors: FormErrors) => ReactNode;
}) {
  const id = useId();
  const [touched, touch] = useState(false);
  const client = useQueryClient();
  const { errors, check } = useFormCheck();
  const attempt = useRef<{ body: string; key: string } | null>(null);
  const [asking, setAsking] = useState<{ form: FormData; question: string }>();
  const save = useMutation({
    mutationFn: async (form: FormData) => {
      const body = JSON.stringify([...form.entries()]);
      if (attempt.current?.body !== body) attempt.current = { body, key: crypto.randomUUID() };
      await send(form, attempt.current.key);
    },
    onSuccess: async () => {
      toast.success(saved);
      onClose();
      await client.invalidateQueries();
    },
  });
  // Someone else changed the record: the page behind the form shows their version once the form closes.
  const close = () => {
    onClose();
    if (save.error instanceof ApiError && save.error.status === 412)
      void client.invalidateQueries();
  };
  return (
    <FormFrame
      surface="dialog"
      title={title}
      {...(description ? { description } : {})}
      busy={save.isPending}
      touched={touched}
      onClose={close}
    >
      <DialogBody>
        <form
          id={id}
          noValidate
          autoComplete="off"
          onChange={() => touch(true)}
          onSubmit={(event) => {
            event.preventDefault();
            if (!check(event.currentTarget)) return;
            const form = new FormData(event.currentTarget);
            if (confirm) setAsking({ form, question: confirm(form) });
            else save.mutate(form);
          }}
        >
          <fieldset disabled={save.isPending} className="flex min-w-0 flex-col gap-4">
            {children(errors)}
            {save.error && <Notice tone="danger" title={changeError(save.error)} />}
          </fieldset>
        </form>
      </DialogBody>
      <DialogFooter>
        <Button variant="ghost" disabled={save.isPending} onClick={close}>
          {m.console_cancel()}
        </Button>
        <Button type="submit" form={id} variant="primary" loading={save.isPending}>
          {submit}
        </Button>
      </DialogFooter>
      {asking && (
        <AlertDialog open onOpenChange={(open) => !open && setAsking(undefined)}>
          <AlertDialogContent>
            <AlertDialogHeader>
              <AlertDialogTitle>{title}</AlertDialogTitle>
              <AlertDialogDescription>{asking.question}</AlertDialogDescription>
            </AlertDialogHeader>
            <AlertDialogFooter>
              <AlertDialogCancel asChild>
                <Button variant="ghost">{m.prepaid_back()}</Button>
              </AlertDialogCancel>
              <Button
                variant="primary"
                onClick={() => {
                  setAsking(undefined);
                  save.mutate(asking.form);
                }}
              >
                {submit}
              </Button>
            </AlertDialogFooter>
          </AlertDialogContent>
        </AlertDialog>
      )}
    </FormFrame>
  );
}
