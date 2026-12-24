import { createFileRoute } from "@tanstack/react-router";

import { ContributionsPage } from "~/features/fees";
import { useScopeUnit } from "~/features/shell";

import { useFeeAccess } from "./-fee-access";

function FeeContributionsPage() {
  return <ContributionsPage unit={useScopeUnit()} can={useFeeAccess("/billing/contributions")} />;
}
export const Route = createFileRoute("/billing/contributions")({ component: FeeContributionsPage });
