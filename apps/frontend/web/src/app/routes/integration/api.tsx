import { createFileRoute } from "@tanstack/react-router";

import { ApiPage } from "~/features/integration";
import { useCanDecide, useReadPermission, useScopeUnit } from "~/features/shell";

const route = "/integration/api";

function ApiRoute() {
  const unit = useScopeUnit();
  const can = {
    askKey: useCanDecide(route, "integration.key.create"),
    approveKey: useCanDecide(route, "integration.key.approve"),
    endKey: useCanDecide(route, "integration.key.revoke"),
    readWebhooks: useReadPermission("integration.webhook.read"),
    addWebhook: useCanDecide(route, "integration.webhook.create"),
    changeWebhook: useCanDecide(route, "integration.webhook.update"),
  };
  return <ApiPage unit={unit} can={can} />;
}
export const Route = createFileRoute("/integration/api")({ component: ApiRoute });
