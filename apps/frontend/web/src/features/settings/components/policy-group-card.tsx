import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { Tag } from "@cendekia/ui/components/tag";
import type { ReactNode } from "react";

import { OptionRow } from "~/components/common/settings-split";

import { policyLabel, schoolDay, valueText } from "../model/policy-text";
import type { Policy } from "../model/settings-repository";

/** The keys of one topic, each with what is in force, what comes next and what is waiting. */
export function PolicyGroupCard({
  icon,
  title,
  policies,
  canPropose,
  onPropose,
}: {
  icon: ReactNode;
  title: string;
  policies: Policy[];
  canPropose: boolean;
  onPropose: (policy: Policy) => void;
}) {
  return (
    <Card>
      <CardHeader icon={icon} title={title} />
      <ul className="flex flex-col divide-y divide-border px-5 pb-2">
        {policies.map((p) => (
          <Row key={p.key} policy={p} canPropose={canPropose} onPropose={onPropose} />
        ))}
      </ul>
    </Card>
  );
}

function inactive(key: Policy["key"]) {
  if (key === "finance.handover_due_time") return m.policy_handover_inactive();
  if (key === "finance.receipt_channels") return m.policy_receipt_inactive();
  return undefined;
}

// A pending proposal never hides an approved change that is still to come (spec 0010 UX-001).
function state(p: Policy) {
  const news = [
    inactive(p.key),
    p.pendingChangeId && m.policy_waiting_principal(),
    p.upcoming &&
      m.policy_upcoming({
        value: valueText(p.upcoming.value, p.key),
        date: schoolDay(p.upcoming.effectiveFrom),
      }),
  ].filter(Boolean);
  if (news.length) return news.join(" · ");
  return p.isDefault
    ? m.policy_since_default()
    : m.settings_since({ date: schoolDay(p.effectiveFrom!) });
}

function valueCell(p: Policy) {
  return (
    <span className="flex items-center gap-2">
      {p.isDefault && <Tag>{m.settings_default()}</Tag>}
      {valueText(p.value, p.key)}
    </span>
  );
}

function proposeButton(p: Policy, onPropose: (policy: Policy) => void) {
  const action = p.money ? m.settings_propose() : m.settings_edit();
  return (
    <Button
      variant="ghost"
      className="pointer-coarse:min-h-11"
      aria-label={`${action} ${policyLabel(p.key)}`}
      onClick={() => onPropose(p)}
    >
      {action}
    </Button>
  );
}

function Row({
  policy: p,
  canPropose,
  onPropose,
}: {
  policy: Policy;
  canPropose: boolean;
  onPropose: (policy: Policy) => void;
}) {
  return (
    <OptionRow
      label={policyLabel(p.key)}
      sub={state(p)}
      tone={p.pendingChangeId ? "pending" : undefined}
      value={valueCell(p)}
      control={
        canPropose && !inactive(p.key) && !p.pendingChangeId
          ? proposeButton(p, onPropose)
          : undefined
      }
    />
  );
}
