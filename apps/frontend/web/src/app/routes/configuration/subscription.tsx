import { createFileRoute } from "@tanstack/react-router";

import { SubscriptionPage } from "~/features/billing";
import { useScopeUnit } from "~/features/shell";
function SubscriptionRoute() {
  return <SubscriptionPage unit={useScopeUnit()} />;
}
export const Route = createFileRoute("/configuration/subscription")({
  component: SubscriptionRoute,
});
