import { useQuery } from "@tanstack/react-query";

import { readSchoolYears } from "~/api/school-years";

/** The school years, and the one the page is about: the one asked for, else the current one. */
export function useSchoolYear(unit: string, asked: string | null) {
  const query = useQuery({
    queryKey: ["academic", unit, "years"],
    queryFn: () => readSchoolYears(unit),
    staleTime: 5 * 60_000,
  });
  const items = query.data ?? [];
  const year =
    items.find(({ id }) => id === asked) ??
    items.find(({ status }) => status === "active") ??
    items[0];
  return { query, items, year };
}
