import { createFileRoute } from "@tanstack/react-router";

import { NotificationsPage } from "~/features/my-account";
import { UpcomingPage, useAccountIdentity } from "~/features/shell";
import { useRepositories } from "~/providers/repositories";

export const Route = createFileRoute("/my-account/notifications")({
  component: NotificationsPageRoute,
});

function NotificationsPageRoute() {
  const { account } = useRepositories();
  const identity = useAccountIdentity();
  return account ? (
    <NotificationsPage repository={account} role={identity.roles[0]?.key} />
  ) : (
    <UpcomingPage />
  );
}
