import { createFileRoute } from "@tanstack/react-router";

import { NotFoundScreen } from "~/components/states/not-found-screen";
import { AccountDetails } from "~/features/identity";
import { ProfilePage } from "~/features/my-account";
import { useAccountIdentity } from "~/features/shell";
import { env } from "~/lib/env";
import { useRepositories } from "~/providers/repositories";

export const Route = createFileRoute("/my-account/profile")({ component: ProfilePageRoute });

function ProfilePageRoute() {
  const { account } = useRepositories();
  const identity = useAccountIdentity();
  return account ? (
    <ProfilePage repository={account} identity={identity} />
  ) : env.VITE_CLERK_PUBLISHABLE_KEY && !env.VITE_API_MOCK ? (
    <AccountDetails />
  ) : (
    <NotFoundScreen />
  );
}
