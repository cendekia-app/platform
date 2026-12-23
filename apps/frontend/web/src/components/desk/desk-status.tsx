import { m } from "@cendekia/i18n/messages";
import { Badge, type BadgeTone } from "@cendekia/ui/components/badge";

import type { DeskStatus } from "./desk-request";

export function statusMeta(status: DeskStatus): { label: string; tone: BadgeTone } {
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

export function DeskBadge({ status }: { status: DeskStatus }) {
  const meta = statusMeta(status);
  return <Badge tone={meta.tone}>{meta.label}</Badge>;
}
