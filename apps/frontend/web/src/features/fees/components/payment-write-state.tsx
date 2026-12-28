import { m } from "@cendekia/i18n/messages";
import { onlineManager } from "@tanstack/react-query";
import { type ComponentProps, useSyncExternalStore } from "react";

import { CashWriteState } from "~/components/states/cash-write-state";

const subscribe = (changed: () => void) => onlineManager.subscribe(changed);

export function usePaymentConnection() {
  return useSyncExternalStore(subscribe, () => onlineManager.isOnline() && navigator.onLine);
}

// Keep the unsent form in place. A request with an uncertain outcome must
// keep its original key until the connection allows an explicit retry.
export function PaymentWriteState({
  write,
  online,
}: ComponentProps<typeof CashWriteState> & { online: boolean }) {
  if (!online)
    return (
      <p role="alert" className="text-sm text-destructive-ink">
        {m.fee_online_disconnected()}
      </p>
    );
  return <CashWriteState write={write} />;
}
