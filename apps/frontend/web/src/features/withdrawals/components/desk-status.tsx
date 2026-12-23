import { m } from "@cendekia/i18n/messages";
import { Badge, type BadgeTone } from "@cendekia/ui/components/badge";

import type { WithdrawalStatus } from "../model/withdrawal-repository";

export function statusMeta(status: WithdrawalStatus): { label: string; tone: BadgeTone } {
  switch (status) {
    case "pending":
      return { label: m.withdrawal_status_pending(), tone: "warning" };
    case "approved":
      return { label: m.withdrawal_status_approved(), tone: "success" };
    case "declined":
      return { label: m.withdrawal_status_declined(), tone: "danger" };
    case "expired":
      return { label: m.withdrawal_status_expired(), tone: "neutral" };
    default:
      return { label: m.withdrawal_status_cancelled(), tone: "neutral" };
  }
}

export function DeskBadge({ status }: { status: WithdrawalStatus }) {
  const meta = statusMeta(status);
  return <Badge tone={meta.tone}>{meta.label}</Badge>;
}
