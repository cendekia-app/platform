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

import { policyLabel } from "../model/policy-text";
import type { PolicyChange } from "../model/settings-repository";

/** Names what is lost before a proposal is withdrawn (design principle 7). */
export function WithdrawDialog({
  change,
  cancel,
  confirm,
}: {
  change: PolicyChange | null;
  cancel: () => void;
  confirm: (change: PolicyChange) => void;
}) {
  return (
    <AlertDialog open={change !== null} onOpenChange={(open) => !open && cancel()}>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>{m.policy_withdraw_title()}</AlertDialogTitle>
          <AlertDialogDescription>
            {change && m.policy_withdraw_body({ name: policyLabel(change.key) })}
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel asChild>
            <Button>{m.settings_cancel()}</Button>
          </AlertDialogCancel>
          <AlertDialogAction asChild>
            <Button variant="danger" onClick={() => change && confirm(change)}>
              {m.policy_withdraw()}
            </Button>
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
