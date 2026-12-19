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

import type { SupportRefusal } from "../model/support-refusal";
import { RefusalNotice } from "./refusal-notice";

type Props = {
  revoking: boolean;
  refusal: SupportRefusal | null;
  onConfirm: () => void;
  onClose: () => void;
};

/** Confirms ending Cendekia's access now; a refusal stays in the dialog so it can be read before closing. */
export function RevokeSupportDialog({ revoking, refusal, onConfirm, onClose }: Props) {
  return (
    <AlertDialog open onOpenChange={(open) => !open && onClose()}>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>{m.access_support_revoke_title()}</AlertDialogTitle>
          <AlertDialogDescription>{m.access_support_revoke_body()}</AlertDialogDescription>
        </AlertDialogHeader>
        {refusal && <RefusalNotice refusal={refusal} />}
        <AlertDialogFooter>
          <AlertDialogCancel asChild>
            <Button variant="ghost">{m.access_cancel()}</Button>
          </AlertDialogCancel>
          <Button variant="danger" loading={revoking} onClick={onConfirm}>
            {m.access_support_revoke()}
          </Button>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
