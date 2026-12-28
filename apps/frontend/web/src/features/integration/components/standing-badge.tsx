import type { ApiKey, Webhook } from "@cendekia/api-client/integration";
import { Badge } from "@cendekia/ui/components/badge";

import { keyStanding, webhookStanding } from "../model/standing";

export function KeyBadge({ of: key }: { of: ApiKey }) {
  const { label, tone } = keyStanding(key);
  return <Badge tone={tone}>{label}</Badge>;
}

export function WebhookBadge({ of: hook }: { of: Webhook }) {
  const { label, tone } = webhookStanding(hook);
  return <Badge tone={tone}>{label}</Badge>;
}
