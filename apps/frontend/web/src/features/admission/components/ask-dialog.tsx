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

import { Failure } from "~/components/forms/form-sheet";
import { useCommand } from "~/components/forms/use-command";

/** Asks once before a step that needs no form. */
export function AskDialog<T>({
  title,
  about,
  submit,
  keep = m.period_cancel(),
  danger,
  send,
  onSaved,
  onClose,
}: {
  title: string;
  about: string;
  submit: string;
  keep?: string;
  danger?: boolean;
  send: () => Promise<T>;
  onSaved: (saved: T) => void;
  onClose: () => void;
}) {
  const command = useCommand<void, T>({ send: () => send(), done: onSaved });
  return (
    <AlertDialog open onOpenChange={(open) => !open && !command.busy && onClose()}>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>{title}</AlertDialogTitle>
          <AlertDialogDescription>{about}</AlertDialogDescription>
          <Failure text={command.failure} />
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel asChild>
            <Button disabled={command.busy}>{keep}</Button>
          </AlertDialogCancel>
          <Button
            variant={danger ? "danger" : "primary"}
            loading={command.busy}
            onClick={() => command.run()}
          >
            {submit}
          </Button>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
