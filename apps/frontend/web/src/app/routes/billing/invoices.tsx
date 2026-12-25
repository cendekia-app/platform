import { createFileRoute } from "@tanstack/react-router";

import { InvoicesPage } from "~/features/fees";
import { useScopeUnit } from "~/features/shell";

import { useFeeAccess } from "./-fee-access";

function FeeInvoicesPage() {
  return <InvoicesPage unit={useScopeUnit()} can={useFeeAccess("/billing/invoices")} />;
}
export const Route = createFileRoute("/billing/invoices")({ component: FeeInvoicesPage });
