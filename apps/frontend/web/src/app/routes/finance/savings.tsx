import { createFileRoute } from "@tanstack/react-router";

import { SavingsPage } from "~/features/savings";

export const Route = createFileRoute("/finance/savings")({
  component: SavingsPage,
});
