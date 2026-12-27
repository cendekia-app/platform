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
import { DialogBody } from "@cendekia/ui/components/dialog";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { useState } from "react";

import { useStaffChange } from "../hooks/use-staff-change";
import { isEmail, type StaffChange } from "../model/staff-access";

const copy = {
  resend: { title: m.entry_resend_title, effect: m.entry_resend_effect, action: m.entry_resend },
  revoke: { title: m.entry_revoke_title, effect: m.entry_revoke_effect, action: m.entry_revoke },
  reset: { title: m.entry_reset_title, effect: m.entry_reset_effect, action: m.entry_reset },
  disable: {
    title: m.entry_disable_title,
    effect: m.entry_disable_effect,
    action: m.entry_disable,
  },
  enable: { title: m.entry_enable_title, effect: m.entry_enable_effect, action: m.entry_enable },
} as const;

/** Says what the change does to the person before it happens; a failure keeps the dialog open to try again. */
export function StaffChangeDialog({
  unit,
  change: { kind, id, version, name },
  onClose,
}: {
  unit: string;
  change: StaffChange;
  onClose: () => void;
}) {
  const [email, setEmail] = useState("");
  const save = useStaffChange(unit, onClose);
  const { title, effect, action } = copy[kind];
  const newEmail = email.trim();
  const invalid = newEmail !== "" && !isEmail(newEmail);
  const grave = kind === "disable" || kind === "revoke";
  return (
    <AlertDialog open onOpenChange={(open) => !open && !save.isPending && onClose()}>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>{title({ name })}</AlertDialogTitle>
          <AlertDialogDescription>{effect({ name })}</AlertDialogDescription>
        </AlertDialogHeader>
        {kind === "reset" && (
          <DialogBody>
            <Field
              label={m.entry_new_email()}
              hint={m.entry_new_email_hint()}
              error={invalid ? m.entry_email_invalid() : undefined}
            >
              <Input
                type="email"
                autoComplete="off"
                maxLength={254}
                value={email}
                onChange={(event) => setEmail(event.target.value)}
              />
            </Field>
          </DialogBody>
        )}
        <AlertDialogFooter>
          <AlertDialogCancel asChild>
            <Button variant="ghost" disabled={save.isPending}>
              {m.entry_cancel()}
            </Button>
          </AlertDialogCancel>
          <Button
            variant={grave ? "danger" : "primary"}
            loading={save.isPending}
            disabled={invalid}
            onClick={() =>
              save.mutate(
                kind === "reset"
                  ? { action: kind, id, version, newEmail }
                  : { action: kind, id, version },
              )
            }
          >
            {action()}
          </Button>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
