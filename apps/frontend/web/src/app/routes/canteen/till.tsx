import { createFileRoute } from "@tanstack/react-router";

import { TillPage } from "~/features/canteen";
import { useScopeUnit } from "~/features/shell";
import { useShell } from "~/features/shell/hooks/use-shell";

const TillRoute = () => (
  <TillPage unit={useScopeUnit()} account={useShell().workspace?.accountId} />
);
export const Route = createFileRoute("/canteen/till")({ component: TillRoute });
