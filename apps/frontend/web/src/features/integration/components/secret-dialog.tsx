import { m } from "@cendekia/i18n/messages";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@cendekia/ui/components/alert-dialog";
import { Button } from "@cendekia/ui/components/button";
import { DialogBody } from "@cendekia/ui/components/dialog";

import { CopyLine } from "./copy-line";

/** A key or signing secret, once. Only the button closes it, because nobody can show it again. */
export function SecretDialog({
  title,
  about,
  label,
  secret,
  onClose,
}: {
  title: string;
  about: string;
  /** What the secret is called. */
  label: string;
  secret: string;
  onClose: () => void;
}) {
  return (
    <AlertDialog open>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>{title}</AlertDialogTitle>
          <AlertDialogDescription>{about}</AlertDialogDescription>
        </AlertDialogHeader>
        <DialogBody className="pt-0">
          <CopyLine text={secret} label={label} />
        </DialogBody>
        <AlertDialogFooter>
          <AlertDialogAction asChild>
            <Button variant="primary" onClick={onClose}>
              {m.api_secret_kept()}
            </Button>
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
