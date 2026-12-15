import { useQuery } from "@tanstack/react-query";

import { useActiveUnit } from "~/hooks";
import { useRepositories } from "~/providers/repositories";

/** The active unit's overview, cached per unit so a unit switch never shows the previous unit's figures. */
export function useSchoolOverview() {
  const { dashboards } = useRepositories();
  const [unit] = useActiveUnit();
  return useQuery({
    queryKey: ["dashboards", "school", unit],
    queryFn: () => dashboards.getSchoolOverview(unit),
  });
}

/** The foundation's overview across its institutions. Its key ends in null, the foundation scope, so leaving the
 * foundation cancels and drops it like any unit's queries. */
export function useFoundationOverview() {
  const { dashboards } = useRepositories();
  return useQuery({
    queryKey: ["dashboards", "foundation", null],
    queryFn: () => dashboards.getFoundationOverview(),
  });
}
