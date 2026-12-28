import { createFileRoute } from "@tanstack/react-router";

import { PlansPage } from "~/features/fees";
import { useScopeUnit } from "~/features/shell";

import { useFeeAccess } from "./-fee-access";

function FeePlansPage() {
  return <PlansPage unit={useScopeUnit()} can={useFeeAccess("/billing/fees")} />;
}
export const Route = createFileRoute("/billing/fees")({ component: FeePlansPage });
