import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";

import { decisions, type Answer } from "../model/consent";

/** A guardian's standing answer in one word. */
export function AnswerBadge({ answer: { decision } }: { answer: Answer }) {
  if (!decision) return <Badge>{m.privacy_consent_none()}</Badge>;
  const { label, tone } = decisions[decision.decision];
  return <Badge tone={tone}>{label()}</Badge>;
}
