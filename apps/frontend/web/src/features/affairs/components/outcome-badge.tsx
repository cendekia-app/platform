import type { ConductReport } from "@cendekia/api-client/affairs";
import { m } from "@cendekia/i18n/messages";
import { Badge, type BadgeTone } from "@cendekia/ui/components/badge";

type Outcome = NonNullable<ConductReport["outcome"]>;

const outcomes: Record<Outcome, { tone: BadgeTone; label: () => string }> = {
  confirmed: { tone: "success", label: m.aff_outcome_confirmed },
  unfounded: { tone: "neutral", label: m.aff_outcome_unfounded },
  referred: { tone: "info", label: m.aff_outcome_referred },
};

export function OutcomeBadge({ outcome }: { outcome: Outcome | undefined }) {
  if (!outcome) return <Badge tone="warning">{m.aff_conduct_open()}</Badge>;
  const { tone, label } = outcomes[outcome];
  return <Badge tone={tone}>{label()}</Badge>;
}
