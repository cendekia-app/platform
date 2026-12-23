import { m } from "@cendekia/i18n/messages";
import { cn } from "@cendekia/ui/lib/utils";

import { env } from "~/lib/env";

/** The running release, for a school to read out when it asks for help. */
export function AppVersion({ className }: { className?: string }) {
  return (
    <footer className={cn("text-xs text-muted-foreground", className)}>
      {m.app_version({ version: env.VITE_APP_VERSION })}
    </footer>
  );
}
