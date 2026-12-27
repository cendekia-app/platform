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

/** Asks once before a step that locks what was filled in. */
export function AskDialog<T>({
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
  send: () => Promise<T>;
  onDone: (result: T) => void;
  onClose: () => void;
}) {
  const command = useCommand<void, T>({ send, done: onDone });
  return (
    <AlertDialog open onOpenChange={(open) => !open && !command.busy && onClose()}>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>{title}</AlertDialogTitle>
          <AlertDialogDescription>{about}</AlertDialogDescription>
        </AlertDialogHeader>
        <Failure text={command.failure} />
        <AlertDialogFooter>
          <AlertDialogCancel asChild>
            <Button disabled={command.busy}>{m.period_cancel()}</Button>
          </AlertDialogCancel>
          <Button variant="primary" loading={command.busy} onClick={() => command.run()}>
            {action}
          </Button>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}

/** Says what is still missing before that step, instead of a button that does nothing. */
export function MissingDialog({
  title,
  lines,
  onClose,
}: {
  title: string;
  lines: string[];
  onClose: () => void;
}) {
  return (
    <AlertDialog open onOpenChange={(open) => !open && onClose()}>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>{title}</AlertDialogTitle>
          <AlertDialogDescription asChild>
            <ul className="flex flex-col gap-1">
              {lines.map((line) => (
                <li key={line}>{line}</li>
              ))}
            </ul>
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel asChild>
            <Button variant="primary">{m.grd_understood()}</Button>
          </AlertDialogCancel>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
