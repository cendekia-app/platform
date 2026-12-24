import type { AssignmentLine } from "@cendekia/api-client/learning";
import { m } from "@cendekia/i18n/messages";
import { Badge, type BadgeTone } from "@cendekia/ui/components/badge";

import { statusOf, type Status } from "../model/work";

const states: Record<Status, { tone: BadgeTone; label: () => string }> = {
  waiting: { tone: "neutral", label: m.lrn_status_waiting },
  scoring: { tone: "warning", label: m.lrn_status_scoring },
  recorded: { tone: "info", label: m.lrn_status_recorded },
  changed: { tone: "warning", label: m.exm_sitting_changed },
  sent: { tone: "success", label: m.exm_sitting_sent },
};

export function AssignmentState({ line }: { line: AssignmentLine }) {
  const { tone, label } = states[statusOf(line)];
  return <Badge tone={tone}>{label()}</Badge>;
}
