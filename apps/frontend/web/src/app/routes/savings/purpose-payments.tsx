import { useQuery } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";

import { PurposePaymentsPage } from "~/features/purpose-payments";
import { LivePayments } from "~/features/savings-requests";
import { shellQueryKey, useCanAct } from "~/features/shell";
import { useActiveUnit } from "~/hooks";
import { useRepositories } from "~/providers/repositories";

function PurposePaymentsRoute() {
  const [unit] = useActiveUnit();
  const { shell } = useRepositories();
  const isDemo = import.meta.env.VITE_API_MOCK === "true";
  const { data } = useQuery({
    queryKey: [...shellQueryKey, "workspace"],
    queryFn: () => shell.getWorkspace(),
    enabled: isDemo,
  });
  const canCreate =
    useCanAct("/savings/purpose-payments", "finance.purpose_payment.create") || isDemo;
  const activeUnitName = data?.units.find((item) => item.id === unit)?.name ?? null;

  if (unit && !isDemo) return <LivePayments key={unit} unit={unit} canCreate={canCreate} />;
  return (
    <PurposePaymentsPage
      key={`${unit ?? "none"}:${activeUnitName ?? ""}`}
      unitName={activeUnitName}
      viewerName={data?.person ?? null}
      canCreate={canCreate}
    />
  );
}

export const Route = createFileRoute("/savings/purpose-payments")({
  component: PurposePaymentsRoute,
});
