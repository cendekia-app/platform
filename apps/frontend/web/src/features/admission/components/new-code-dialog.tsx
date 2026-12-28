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
import { useState } from "react";

import { CodeCard } from "~/components/display/code-card";
import { Failure } from "~/components/forms/form-sheet";
import { useCommand } from "~/components/forms/use-command";

/** A family lost its code. The office checks who they are, and the new code ends the old one. */
export function NewCodeDialog({
  name,
  renew,
  onClose,
}: {
  name: string;
  renew: () => Promise<string>;
  onClose: () => void;
}) {
  const [code, setCode] = useState<string>();
  const command = useCommand<void, string>({ send: () => renew(), done: setCode });
  return (
    <AlertDialog open onOpenChange={(open) => !open && !command.busy && onClose()}>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>
            {code ? m.online_code_made() : m.online_code_ask({ name })}
          </AlertDialogTitle>
          <AlertDialogDescription>
            {code ? m.online_code_give() : m.online_code_about()}
          </AlertDialogDescription>
        </AlertDialogHeader>
        {code && <CodeCard code={code} />}
        <Failure text={command.failure} />
        <AlertDialogFooter>
          <AlertDialogCancel asChild>
            <Button disabled={command.busy}>{code ? m.adm_done() : m.period_cancel()}</Button>
          </AlertDialogCancel>
          {!code && (
            <Button variant="primary" loading={command.busy} onClick={() => command.run()}>
              {m.online_new_code()}
            </Button>
          )}
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
