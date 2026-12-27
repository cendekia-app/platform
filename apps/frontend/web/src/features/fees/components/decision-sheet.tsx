import type { FeeDecision } from "@cendekia/api-client/finance";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import { Select } from "@cendekia/ui/components/select";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { useState, type ReactNode } from "react";
import { toast } from "sonner";

import { Failure } from "~/components/forms/form-sheet";
import { useCommand } from "~/components/forms/use-command";

import { decisionReasons, options } from "../model/words";

const refusals = options(decisionReasons, [
  "evidence_insufficient",
  "duplicate",
  "policy_mismatch",
]);

/** One proposal in full. Someone who may decide approves it at once, or says why not. */
export function DecisionSheet({
  title,
  children,
  decide,
  onDecided,
  onClose,
  aside,
}: {
  title: string;
  children: ReactNode;
  /** Missing when this person cannot decide, or nothing waits for a decision. */
  decide?: (key: string, decision: FeeDecision) => Promise<unknown>;
  onDecided: () => void;
  onClose: () => void;
  /** Another step the record allows, such as asking to stop a relief. */
  aside?: ReactNode;
}) {
  const [refusing, setRefusing] = useState(false);
  const [reason, setReason] = useState<FeeDecision["decisionReason"]>();
  const command = useCommand<FeeDecision, FeeDecision["decision"]>({
    send: async (key, decision) => {
      await decide?.(key, decision);
      return decision.decision;
    },
    done: (decision) => {
      toast.success(decision === "approve" ? m.fee_decided_approve() : m.fee_decided_reject());
      onDecided();
    },
  });
  return (
    <Sheet open onOpenChange={(visible) => !visible && !command.busy && onClose()}>
      <SheetContent aria-describedby={undefined}>
        <SheetHeader>
          <SheetTitle>{title}</SheetTitle>
        </SheetHeader>
        <SheetBody className="flex flex-col gap-5">
          {children}
          {refusing && (
            <Field label={m.fee_reject_reason()}>
              <Select
                placeholder={m.search_select_prompt()}
                value={reason}
                onValueChange={(value) => {
                  command.changed();
                  setReason(value as FeeDecision["decisionReason"]);
                }}
                options={refusals}
              />
            </Field>
          )}
          <Failure text={command.failure} />
        </SheetBody>
        {(decide ?? aside) && (
          <SheetFooter>
            {aside}
            {decide &&
              (refusing ? (
                <>
                  <Button
                    variant="ghost"
                    disabled={command.busy}
                    onClick={() => setRefusing(false)}
                  >
                    {m.fee_back()}
                  </Button>
                  <Button
                    className="sm:ml-auto"
                    variant="danger"
                    disabled={!reason}
                    loading={command.busy}
                    onClick={() =>
                      reason && command.run({ decision: "reject", decisionReason: reason })
                    }
                  >
                    {m.fee_reject()}
                  </Button>
                </>
              ) : (
                <>
                  <Button variant="ghost" disabled={command.busy} onClick={() => setRefusing(true)}>
                    {m.fee_reject()}
                  </Button>
                  <Button
                    className="sm:ml-auto"
                    variant="primary"
                    loading={command.busy}
                    onClick={() =>
                      command.run({ decision: "approve", decisionReason: "evidence_confirmed" })
                    }
                  >
                    {m.fee_approve()}
                  </Button>
                </>
              ))}
          </SheetFooter>
        )}
      </SheetContent>
    </Sheet>
  );
}
