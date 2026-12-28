import { createFileRoute } from "@tanstack/react-router";

import { SubscriptionInvoicesPage } from "~/features/billing";
import { useBoardFoundation, useScopeUnit } from "~/features/shell";

function SubscriptionInvoicesRoute() {
  return (
    <SubscriptionInvoicesPage from={{ unit: useScopeUnit(), foundation: useBoardFoundation() }} />
  );
}

export const Route = createFileRoute("/subscription/invoices")({
  component: SubscriptionInvoicesRoute,
});
