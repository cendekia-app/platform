import { m } from "@cendekia/i18n/messages";
import { Badge, type BadgeTone } from "@cendekia/ui/components/badge";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { ClockCounterClockwiseIcon } from "@phosphor-icons/react";

import { OptionRow } from "~/components/common/settings-split";

import { policyLabel, schoolDay, valueText } from "../model/policy-text";
import type { PolicyChange } from "../model/settings-repository";

const historyIcon = <ClockCounterClockwiseIcon aria-hidden />;
const statuses: Record<PolicyChange["status"], { tone: BadgeTone; label: () => string }> = {
  proposed: { tone: "warning", label: m.settings_pending },
  approved: { tone: "success", label: m.policy_status_approved },
  rejected: { tone: "neutral", label: m.policy_status_rejected },
  withdrawn: { tone: "neutral", label: m.policy_status_withdrawn },
  superseded: { tone: "neutral", label: m.policy_status_superseded },
};

function statusBadge(status: PolicyChange["status"]) {
  return <Badge tone={statuses[status].tone}>{statuses[status].label()}</Badge>;
}

export function ChangeHistory({
  changes,
  who,
}: {
  changes: PolicyChange[];
  who: (id: string) => string;
}) {
  return (
    <Card>
      <CardHeader icon={historyIcon} title={m.policy_history_title()} />
      <ul className="flex flex-col divide-y divide-border px-5 pb-2">
        {changes.map((c) => (
          <OptionRow
            key={c.id}
            label={policyLabel(c.key)}
            sub={m.policy_history_line({
              value: valueText(c.value, c.key),
              date: schoolDay(c.effectiveFrom),
              name: who(c.proposedBy),
            })}
            control={statusBadge(c.status)}
          />
        ))}
      </ul>
    </Card>
  );
}
