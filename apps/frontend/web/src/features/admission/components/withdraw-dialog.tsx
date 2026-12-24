import type { OwnApplication } from "@cendekia/api-client/admission";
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

/** The family gives its application up. It cannot be taken back, so it asks once. */
export function WithdrawDialog({
  name,
  withdraw,
  onSaved,
  onClose,
}: {
  name: string;
  withdraw: () => Promise<OwnApplication>;
  onSaved: (own: OwnApplication) => void;
  onClose: () => void;
}) {
  const command = useCommand<void, OwnApplication>({ send: () => withdraw(), done: onSaved });
  return (
    <AlertDialog open onOpenChange={(open) => !open && !command.busy && onClose()}>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>{m.apply_withdraw_ask({ name })}</AlertDialogTitle>
          <AlertDialogDescription>{m.apply_withdraw_about()}</AlertDialogDescription>
        </AlertDialogHeader>
        <Failure text={command.failure} />
        <AlertDialogFooter>
          <AlertDialogCancel asChild>
            <Button disabled={command.busy}>{m.apply_keep()}</Button>
          </AlertDialogCancel>
          <Button variant="danger" loading={command.busy} onClick={() => command.run()}>
            {m.apply_withdraw()}
          </Button>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
