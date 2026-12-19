import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";

import type { AccountStatus } from "../model/savings-accounts-repository";

const TONE: Record<AccountStatus, "success" | "warning" | "neutral"> = {
  active: "success",
  frozen: "warning",
  closed: "neutral",
};

export function accountStatusLabel(status: AccountStatus): string {
  switch (status) {
    case "active":
      return m.savings_accounts_status_active();
    case "frozen":
      return m.savings_accounts_status_frozen();
    default:
      return m.savings_accounts_status_closed();
  }
}

export function AccountStatusBadge({ status }: { status: AccountStatus }) {
  return <Badge tone={TONE[status]}>{accountStatusLabel(status)}</Badge>;
}

export function formatSignedRupiah(amount: number): string {
  if (amount > 0) return `+${formatRupiah(amount)}`;
  if (amount < 0) return `−${formatRupiah(Math.abs(amount))}`;
  return formatRupiah(0);
}
