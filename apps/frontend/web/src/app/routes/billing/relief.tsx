import { createFileRoute } from "@tanstack/react-router";

import { ReliefPage } from "~/features/fees";
import { useScopeUnit } from "~/features/shell";

import { useFeeAccess } from "./-fee-access";

function FeeReliefPage() {
  return <ReliefPage unit={useScopeUnit()} can={useFeeAccess("/billing/relief")} />;
}
export const Route = createFileRoute("/billing/relief")({ component: FeeReliefPage });
