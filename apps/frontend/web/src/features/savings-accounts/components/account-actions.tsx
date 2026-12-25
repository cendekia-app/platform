import type { BlockSavingsCardRequestReason, SavingsAccount } from "@cendekia/api-client/finance";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import {
  Dialog,
  DialogBody,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@cendekia/ui/components/dialog";
import { Field } from "@cendekia/ui/components/field";
import {
  Menu,
  MenuContent,
  MenuItem,
  MenuSeparator,
  MenuTrigger,
} from "@cendekia/ui/components/menu";
import { Textarea } from "@cendekia/ui/components/textarea";
import {
  ArrowsClockwiseIcon,
  CaretDownIcon,
  IdentificationCardIcon,
  LockSimpleIcon,
  LockSimpleOpenIcon,
  ProhibitIcon,
  XCircleIcon,
} from "@phosphor-icons/react";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import {
  allowedActions,
  type AccountCommands,
  type AccountRights,
  type Action,
} from "../model/live-actions";

/** `account` is the state the person saw when they chose; the write is refused if it has changed since. */
type Request = { action: Action; key: string; account: SavingsAccount };

const copy = {
  issue: {
    label: m.savings_accounts_issue,
    effect: m.savings_accounts_issue_effect,
    icon: IdentificationCardIcon,
    grave: false,
  },
  replace: {
    label: m.savings_accounts_replace,
    effect: m.savings_accounts_replace_effect,
    icon: ArrowsClockwiseIcon,
    grave: false,
  },
  reopen: {
    label: m.savings_accounts_reopen_title,
    effect: m.savings_accounts_reopen_effect,
    icon: LockSimpleOpenIcon,
    grave: false,
  },
  block: {
    label: m.savings_accounts_block,
    effect: m.savings_accounts_block_effect,
    icon: ProhibitIcon,
    grave: true,
  },
  freeze: {
    label: m.savings_accounts_freeze_title,
    effect: m.savings_accounts_freeze_effect,
    icon: LockSimpleIcon,
    grave: true,
  },
  close: {
    label: m.savings_accounts_close,
    effect: m.savings_accounts_close_effect,
    icon: XCircleIcon,
    grave: true,
  },
} as const;
const order = ["issue", "replace", "reopen", "block", "freeze", "close"] as const;

/** Everything this person may change about the account, behind one button, each change confirmed on its own. */
export function AccountActions({
  commands,
  rights,
  account,
  name,
  unitId,
}: {
  commands: AccountCommands;
  rights: AccountRights;
  account: SavingsAccount;
  name: string;
  unitId?: string;
}) {
  const [request, setRequest] = useState<Request>();
  const allowed = allowedActions(account, rights);
  // Closing waits for the money to settle; the menu says so rather than leaving the action out.
  const closeLater =
    rights.status &&
    rights.treasurer &&
    (account.status === "active" || account.status === "frozen") &&
    !allowed.includes("close");
  if (!allowed.length && !closeLater) return null;
  const items = order.filter((action) => allowed.includes(action));
  const mild = items.filter((action) => !copy[action].grave);
  const grave = items.filter((action) => copy[action].grave);
  const item = (action: Action) => {
    const { icon: Icon, label } = copy[action];
    return (
      <MenuItem
        key={action}
        onSelect={() => setRequest({ action, account, key: crypto.randomUUID() })}
      >
        <Icon aria-hidden />
        {label()}
      </MenuItem>
    );
  };
  return (
    <>
      <Menu>
        <MenuTrigger asChild>
          <Button>
            {m.savings_accounts_manage()}
            <CaretDownIcon aria-hidden className="-mr-1 text-faint-foreground" />
          </Button>
        </MenuTrigger>
        <MenuContent className="max-w-72">
          {mild.map(item)}
          {mild.length > 0 && (grave.length > 0 || closeLater) && <MenuSeparator />}
          {grave.map(item)}
          {closeLater && (
            <MenuItem disabled className="h-auto items-start py-2 pointer-fine:h-auto">
              <XCircleIcon aria-hidden className="mt-0.5" />
              <span>
                <span className="block">{m.savings_accounts_close()}</span>
                <span className="block text-xs">{m.savings_accounts_close_hint()}</span>
              </span>
            </MenuItem>
          )}
        </MenuContent>
      </Menu>
      {request && (
        <ConfirmAction
          key={request.key}
          request={request}
          name={name}
          apply={(command) => commands.applyAction(request.account, unitId, command)}
          onClose={() => setRequest(undefined)}
        />
      )}
    </>
  );
}

function ConfirmAction({
  request: { action, key },
  name,
  apply,
  onClose,
}: {
  request: Request;
  name: string;
  apply: (command: Parameters<AccountCommands["applyAction"]>[2]) => Promise<boolean>;
  onClose: () => void;
}) {
  const client = useQueryClient();
  const [reason, setReason] = useState("");
  const [blockReason, setBlockReason] = useState<BlockSavingsCardRequestReason>("lost");
  const save = useMutation({
    mutationFn: () => apply({ action, key, reason, blockReason }),
    onSuccess: (applied) => {
      if (applied) toast.success(m.savings_accounts_saved(), { description: name });
      else toast.warning(m.savings_accounts_changed());
      onClose();
    },
    // The app's query client says why it failed; the dialog stays open for another try.
    onSettled: () => client.invalidateQueries({ queryKey: ["savings-accounts"] }),
  });
  const { label, effect, grave } = copy[action];
  const reasons: { value: BlockSavingsCardRequestReason; label: string }[] = [
    { value: "lost", label: m.savings_accounts_lost() },
    { value: "damaged", label: m.savings_accounts_damaged() },
    { value: "misuse", label: m.savings_accounts_misuse() },
  ];
  return (
    <Dialog open onOpenChange={(open) => !open && !save.isPending && onClose()}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{label()}</DialogTitle>
          <DialogDescription>{effect({ name })}</DialogDescription>
        </DialogHeader>
        {action === "freeze" && (
          <DialogBody>
            <Field
              label={m.savings_accounts_reason_label()}
              hint={m.savings_accounts_reason_live()}
            >
              <Textarea
                rows={3}
                maxLength={500}
                value={reason}
                placeholder={m.savings_accounts_reason_freeze_ph()}
                onChange={(event) => setReason(event.target.value)}
              />
            </Field>
          </DialogBody>
        )}
        {action === "block" && (
          <DialogBody>
            <Field label={m.savings_accounts_reason_label()}>
              <ChoiceGroup
                value={blockReason}
                onValueChange={(value) =>
                  setBlockReason(reasons.find((item) => item.value === value)?.value ?? "lost")
                }
              >
                {reasons.map((item) => (
                  <ChoiceItem key={item.value} value={item.value}>
                    {item.label}
                  </ChoiceItem>
                ))}
              </ChoiceGroup>
            </Field>
          </DialogBody>
        )}
        <DialogFooter>
          <Button variant="ghost" disabled={save.isPending} onClick={onClose}>
            {m.savings_accounts_cancel()}
          </Button>
          <Button
            variant={grave ? "danger" : "primary"}
            loading={save.isPending}
            disabled={action === "freeze" && reason.trim().length < 10}
            onClick={() => save.mutate()}
          >
            {label()}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
