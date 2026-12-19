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

import type { Member } from "../model/access-repository";
import type { MembershipRefusal } from "../model/refusal";
import { RefusalNotice } from "./refusal-notice";

type Props = {
  member: Member;
  revoking: boolean;
  refusal: MembershipRefusal | null;
  onConfirm: () => void;
  onClose: () => void;
};

/** Confirms taking a member's access away; a refusal stays in the dialog so it can be read before closing. */
export function RevokeDialog({ member, revoking, refusal, onConfirm, onClose }: Props) {
  const name = member.name ?? m.access_unnamed();
  return (
    <AlertDialog open onOpenChange={(open) => !open && onClose()}>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>{m.access_revoke_title({ name })}</AlertDialogTitle>
          <AlertDialogDescription>{m.access_revoke_body({ name })}</AlertDialogDescription>
        </AlertDialogHeader>
        {refusal && <RefusalNotice refusal={refusal} />}
        <AlertDialogFooter>
          <AlertDialogCancel asChild>
            <Button variant="ghost">{m.access_cancel()}</Button>
          </AlertDialogCancel>
          <Button variant="danger" loading={revoking} onClick={onConfirm}>
            {m.access_revoke()}
          </Button>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
