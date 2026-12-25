import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { CheckCircleIcon, CheckIcon } from "@phosphor-icons/react";

import { policyLabel, schoolDay } from "../model/policy-text";
import type { Policy, PolicyChange, SettingsRepository } from "../model/settings-repository";
import { PolicyDiff } from "./policy-diff";
import { ProposeForm } from "./propose-form";
import { RejectForm } from "./reject-form";

export type SheetTask =
  | { kind: "propose"; policy: Policy }
  | { kind: "reject"; change: PolicyChange }
  | { kind: "done"; title: string; change: PolicyChange };

function nextStep({ status, effectiveFrom }: PolicyChange) {
  const date = schoolDay(effectiveFrom);
  if (status === "proposed") return m.policy_next_proposed({ date });
  if (status === "approved") return m.policy_next_approved({ date });
  return m.policy_next_unchanged();
}

/** The result screen of a money action: what changed, from when, who acts next (design principle 6). */
function Result({
  change,
  title,
  close,
}: {
  change: PolicyChange;
  title: string;
  close: () => void;
}) {
  return (
    <Sheet
      open
      onOpenChange={(open) => {
        if (!open) close();
      }}
    >
      <SheetContent>
        <SheetHeader>
          <SheetTitle>{policyLabel(change.key)}</SheetTitle>
        </SheetHeader>
        <SheetBody className="flex flex-col gap-4">
          <output className="flex items-center gap-3">
            <CheckCircleIcon className="size-8 shrink-0 text-success" aria-hidden />
            <span className="text-base font-semibold">{title}</span>
          </output>
          <PolicyDiff policy={change.key} before={change.previousValue} after={change.value} />
          <p className="text-sm">{nextStep(change)}</p>
        </SheetBody>
        <SheetFooter className="flex-col-reverse sm:flex-row">
          <Button
            variant="primary"
            className="w-full sm:w-auto pointer-coarse:min-h-11"
            onClick={close}
          >
            <CheckIcon aria-hidden />
            {m.policy_done()}
          </Button>
        </SheetFooter>
      </SheetContent>
    </Sheet>
  );
}

export function PolicySheet({
  task,
  ...shared
}: {
  task: SheetTask;
  unit: string;
  settings: SettingsRepository;
  close: () => void;
  done: (title: string, change: PolicyChange) => void;
  refresh: () => Promise<unknown>;
}) {
  if (task.kind === "propose") return <ProposeForm policy={task.policy} {...shared} />;
  if (task.kind === "reject") return <RejectForm change={task.change} {...shared} />;
  return <Result change={task.change} title={task.title} close={shared.close} />;
}
