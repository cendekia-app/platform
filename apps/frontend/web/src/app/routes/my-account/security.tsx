import { createFileRoute } from "@tanstack/react-router";

import { AccountDetails } from "~/features/identity";
import { SecurityPage } from "~/features/my-account";
import { UpcomingPage } from "~/features/shell";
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
    <UpcomingPage />
  );
}
