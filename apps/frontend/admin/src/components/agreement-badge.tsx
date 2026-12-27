import { m } from "@cendekia/i18n/messages";
import { Badge, type BadgeTone } from "@cendekia/ui/components/badge";

import type { AgreementState } from "~/lib/agreement-state";

const states: Record<AgreementState, { tone: BadgeTone; label: () => string }> = {
  active: { tone: "success", label: m.console_state_active },
  ending: { tone: "warning", label: m.console_state_ending },
  upcoming: { tone: "info", label: m.console_state_upcoming },
  ended: { tone: "neutral", label: m.console_state_ended },
};

export function AgreementBadge({ state }: { state: AgreementState }) {
  return <Badge tone={states[state].tone}>{states[state].label()}</Badge>;
}
