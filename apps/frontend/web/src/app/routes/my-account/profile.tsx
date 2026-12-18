import { createFileRoute } from "@tanstack/react-router";

import { ProfilePage } from "~/features/my-account";
import { UpcomingPage, useAccountIdentity } from "~/features/shell";
import { useRepositories } from "~/providers/repositories";

export const Route = createFileRoute("/my-account/profile")({ component: ProfilePageRoute });

function ProfilePageRoute() {
  const { account } = useRepositories();
  const identity = useAccountIdentity();
  return account ? <ProfilePage repository={account} identity={identity} /> : <UpcomingPage />;
}
