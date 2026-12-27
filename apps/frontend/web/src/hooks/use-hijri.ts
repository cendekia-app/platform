import { listPolicies, type Policy } from "@cendekia/api-client/setting";
import { useQuery } from "@tanstack/react-query";
import { useMemo } from "react";

import { json } from "~/api/desk-requests";
import { readAll } from "~/api/savings-accounts";
import { hijriBy, type HijriOf } from "~/lib/hijri";

/** The Hijri calendar of a school, by its policy. Until that is read, and when it cannot be, no date shows. */
export function useHijri(unit: string): HijriOf {
  const { data } = useQuery({
    queryKey: ["setting", unit, "hijri"],
    queryFn: async () => {
      const policies = await readAll<Policy>((page) =>
        listPolicies({ module: "roster", limit: 200, ...page }, json(unit)),
      );
      return policies.find(({ key }) => key === "roster.hijri_calendar")?.value.choice ?? "hidden";
    },
    staleTime: 60_000,
  });
  return useMemo(() => hijriBy(data), [data]);
}
