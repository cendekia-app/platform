import { createFileRoute } from "@tanstack/react-router";

import { SecurityPage } from "~/features/my-account";
import { UpcomingPage } from "~/features/shell";
import { useRepositories } from "~/providers/repositories";

export const Route = createFileRoute("/my-account/security")({ component: SecurityPageRoute });

function SecurityPageRoute() {
  const { account } = useRepositories();

  return account ? <SecurityPage repository={account} /> : <UpcomingPage />;
}
