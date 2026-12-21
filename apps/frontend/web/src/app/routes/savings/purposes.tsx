import { m } from "@cendekia/i18n/messages";
import { useQuery } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";

import { Page, PageHeader } from "~/components/page/page";
import { PurposesPage } from "~/features/purposes";
import { PurposeList } from "~/features/savings-requests";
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
  if (unit && import.meta.env.VITE_API_MOCK !== "true")
    return (
      <Page key={unit}>
        <PageHeader title={m.nav_purposes()} />
        <PurposeList unit={unit} propose={canPropose} />
      </Page>
    );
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
