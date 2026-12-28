import { useQuery } from "@tanstack/react-query";

import { useActiveUnit } from "~/hooks";
import { useRepositories } from "~/providers/repositories";

import { usePeriod } from "./use-period";

/** The active unit's overview, cached per period and unit so a unit switch never shows the previous unit's figures. */
export function useSchoolOverview() {
  const { dashboards } = useRepositories();
  const [unit] = useActiveUnit();
  const period = usePeriod();
  return useQuery({
    queryKey: ["dashboards", "school", period, unit],
    queryFn: () => dashboards.getSchoolOverview(unit, period),
  });
}

/** The foundation snapshot ignores the school attendance range. The null scope makes it drop on workspace exit. */
export function useFoundationOverview() {
  const { dashboards } = useRepositories();
  return useQuery({
    queryKey: ["dashboards", "foundation", null],
    queryFn: () => dashboards.getFoundationOverview(),
  });
}
