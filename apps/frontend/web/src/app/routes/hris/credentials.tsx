import { createFileRoute } from "@tanstack/react-router";

import { OwnCredentialsPage } from "~/features/hr";
import { useScopeUnit } from "~/features/shell";

function CredentialsRoute() {
  return <OwnCredentialsPage unit={useScopeUnit()} />;
}
export const Route = createFileRoute("/hris/credentials")({ component: CredentialsRoute });
