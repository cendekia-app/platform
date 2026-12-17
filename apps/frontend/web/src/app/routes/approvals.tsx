import { useQuery } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";

import { ApprovalsPage } from "~/features/approvals";
import { shellQueryKey, useCanAct } from "~/features/shell";
import { useActiveUnit } from "~/hooks";
import { useRepositories } from "~/providers/repositories";

function ApprovalsRoute() {
  const [unit] = useActiveUnit();
  const { shell } = useRepositories();
  const { data } = useQuery({
    queryKey: [...shellQueryKey, "workspace"],
    queryFn: () => shell.getWorkspace(),
    enabled: import.meta.env.VITE_API_MOCK === "true",
  });
  const canApprovePayment = useCanAct(
    "/savings/purpose-payments",
    "finance.purpose_payment.approve",
  );
  const canApprovePurpose = useCanAct("/savings/purposes", "finance.purpose.approve");
  const canApprove =
    import.meta.env.VITE_API_MOCK === "true" || canApprovePayment || canApprovePurpose;

  return <ApprovalsPage key={unit} viewerName={data?.person ?? null} canApprove={canApprove} />;
}

export const Route = createFileRoute("/approvals")({ component: ApprovalsRoute });
