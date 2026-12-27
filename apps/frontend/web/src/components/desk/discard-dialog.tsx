import { m } from "@cendekia/i18n/messages";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@cendekia/ui/components/alert-dialog";
import { Button } from "@cendekia/ui/components/button";
import { ArrowLeftIcon } from "@phosphor-icons/react";

/** Asks before a form with typed content closes. */
export function DiscardDialog({
  body,
  open,
  onOpenChange,
  onDiscard,
}: {
  body: string;
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onDiscard: () => void;
}) {
  return (
    <AlertDialog open={open} onOpenChange={onOpenChange}>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>{m.withdrawal_discard_title()}</AlertDialogTitle>
          <AlertDialogDescription>{body}</AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel asChild>
            <Button variant="primary">
              <ArrowLeftIcon aria-hidden />
              {m.withdrawal_keep_editing()}
            </Button>
          </AlertDialogCancel>
          <AlertDialogAction asChild>
            <Button variant="danger" onClick={onDiscard}>
              {m.withdrawal_discard_confirm()}
            </Button>
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
