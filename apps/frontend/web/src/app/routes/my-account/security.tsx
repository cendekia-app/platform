import { createFileRoute } from "@tanstack/react-router";

import { NotFoundScreen } from "~/components/states/not-found-screen";
import { AccountDetails } from "~/features/identity";
import { SecurityPage } from "~/features/my-account";
import { env } from "~/lib/env";
import { useRepositories } from "~/providers/repositories";

export const Route = createFileRoute("/my-account/security")({ component: SecurityPageRoute });

function SecurityPageRoute() {
  const { account } = useRepositories();

  return account ? (
    <SecurityPage repository={account} />
  ) : env.VITE_CLERK_PUBLISHABLE_KEY && !env.VITE_API_MOCK ? (
    <AccountDetails security />
  ) : (
    <NotFoundScreen />
  );
}
