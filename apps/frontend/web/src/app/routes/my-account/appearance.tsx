import { createFileRoute } from "@tanstack/react-router";

import { AppearancePage } from "~/features/my-account";
import { useShell } from "~/features/shell/hooks/use-shell";

function AppearanceRoute() {
  const { theme } = useShell();
  return <AppearancePage theme={theme.theme} toggleTheme={theme.toggle} />;
}

export const Route = createFileRoute("/my-account/appearance")({ component: AppearanceRoute });
