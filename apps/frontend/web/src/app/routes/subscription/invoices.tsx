import { createFileRoute } from "@tanstack/react-router";

import { SubscriptionInvoicesPage } from "~/features/billing";
import { useScopeUnit } from "~/features/shell";

function SubscriptionInvoicesRoute() {
  return <SubscriptionInvoicesPage unit={useScopeUnit()} />;
}

export const Route = createFileRoute("/subscription/invoices")({
  component: SubscriptionInvoicesRoute,
});
