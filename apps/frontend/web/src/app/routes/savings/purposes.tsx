import { useQuery } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";

import { PurposesPage } from "~/features/purposes";
import { shellQueryKey, useCanAct } from "~/features/shell";
import { useActiveUnit } from "~/hooks";
import { useRepositories } from "~/providers/repositories";

function PurposesRoute() {
  const [unit] = useActiveUnit();
  const { shell, savingsDesk } = useRepositories();
  const { data } = useQuery({
    queryKey: [...shellQueryKey, "workspace"],
    queryFn: () => shell.getWorkspace(),
    enabled: import.meta.env.VITE_API_MOCK === "true",
  });
  const canPropose = useCanAct("/savings/purposes", "finance.purpose.propose");
  const demoWrite = useCanAct("/savings/purposes", "finance.purpose.create");
  return (
    <PurposesPage
      key={unit}
      repository={savingsDesk?.(unit ?? null).purposes}
      viewerName={data?.person ?? null}
      canPropose={canPropose || (import.meta.env.VITE_API_MOCK === "true" && demoWrite)}
    />
  );
}

export const Route = createFileRoute("/savings/purposes")({ component: PurposesRoute });
