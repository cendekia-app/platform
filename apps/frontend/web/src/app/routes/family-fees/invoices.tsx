import { createFileRoute } from "@tanstack/react-router";

import { FamilyInvoicesPage } from "~/features/family";

export const Route = createFileRoute("/family-fees/invoices")({
  component: FamilyInvoicesPage,
});
