import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { CheckIcon, ClockIcon } from "@phosphor-icons/react";

import { policyLabel, schoolDay } from "../model/policy-text";
import type { PolicyChange } from "../model/settings-repository";
import { PolicyDiff } from "./policy-diff";

const waitingIcon = <ClockIcon aria-hidden />;

interface Actions {
  canApprove: boolean;
  canPropose: boolean;
  busy: string;
  onWithdraw: (change: PolicyChange) => void;
  onReject: (change: PolicyChange) => void;
  onApprove: (change: PolicyChange) => void;
}

/** Proposals waiting for a decision, old and new side by side. */
export function PendingChanges({
  changes,
  me,
  who,
  ...actions
}: Actions & { changes: PolicyChange[]; me?: string; who: (id: string) => string }) {
  return (
    <Card>
      <CardHeader icon={waitingIcon} title={m.policy_waiting_title()} />
      <ul className="flex flex-col divide-y divide-border px-5 pb-2">
        {changes.map((c, index) => (
          <Pending
            key={c.id}
            change={c}
            mine={c.proposedBy === me}
            first={index === 0}
            proposer={who(c.proposedBy)}
            {...actions}
          />
        ))}
      </ul>
    </Card>
  );
}

function turn(canApprove: boolean, mine: boolean) {
  if (!canApprove) return m.policy_waiting_principal();
  return mine ? m.policy_other_principal() : m.policy_your_turn();
}

function Pending({
  change: c,
  mine,
  first,
  proposer,
  ...actions
}: Actions & { change: PolicyChange; mine: boolean; first: boolean; proposer: string }) {
  return (
    <li className="flex flex-col gap-3 py-4" aria-label={policyLabel(c.key)}>
      <div>
        <h3 className="text-sm font-semibold">{policyLabel(c.key)}</h3>
        <p className="mt-0.5 text-sm text-muted-foreground">
          {m.policy_proposed_by({ name: proposer, date: schoolDay(c.effectiveFrom) })}
        </p>
        <p className="text-sm break-words">{m.policy_reason_line({ reason: c.reason })}</p>
      </div>
      <PolicyDiff policy={c.key} before={c.previousValue} after={c.value} />
      <div className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-end">
        <p className="text-sm text-warning-ink sm:mr-auto">{turn(actions.canApprove, mine)}</p>
        {mine && actions.canPropose && (
          <Button
            className="pointer-coarse:min-h-11"
            loading={actions.busy === c.id}
            onClick={() => actions.onWithdraw(c)}
          >
            {m.policy_withdraw()}
          </Button>
        )}
        {actions.canApprove && !mine && (
          <>
            <Button
              className="pointer-coarse:min-h-11"
              disabled={actions.busy === c.id}
              onClick={() => actions.onReject(c)}
            >
              {m.policy_reject()}
            </Button>
            <Button
              className="pointer-coarse:min-h-11"
              variant={first ? "primary" : "secondary"}
              loading={actions.busy === c.id}
              onClick={() => actions.onApprove(c)}
            >
              <CheckIcon aria-hidden />
              {m.policy_approve()}
            </Button>
          </>
        )}
      </div>
    </li>
  );
}
