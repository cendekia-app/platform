import { createFileRoute } from "@tanstack/react-router";

import { usePrincipalUnit, useScopeUnit } from "~/features/shell";
import { MemorisationPage } from "~/features/tahfizh";

export const Route = createFileRoute("/tahfizh/memorisation")({
  component: function MemorisationRoute() {
    return <MemorisationPage unit={useScopeUnit()} principal={usePrincipalUnit()} />;
  },
});
