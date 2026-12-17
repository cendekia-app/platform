import { useQuery } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";

import { UnitsPage } from "~/features/master-data";
import { useCanAct, shellQueryKey } from "~/features/shell";
import { useActiveUnit } from "~/hooks";
import { useRepositories } from "~/providers/repositories";

function UnitsRoute() {
  const [unit] = useActiveUnit();
  const { shell } = useRepositories();
  const { data } = useQuery({
    queryKey: [...shellQueryKey, "workspace"],
    queryFn: () => shell.getWorkspace(),
    enabled: import.meta.env.VITE_API_MOCK === "true",
  });
  const canActLive = useCanAct("/institution/units", "org.unit_identity.create");
  const canAct = import.meta.env.VITE_API_MOCK === "true" || canActLive;
  return <UnitsPage workspace={data} key={unit} unit={unit} canAct={canAct} />;
}
export const Route = createFileRoute("/institution/units")({ component: UnitsRoute });
