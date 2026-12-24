import { formatIsoDate } from "@cendekia/i18n";
import { useQuery } from "@tanstack/react-query";

import { readSchoolYears } from "~/api/school-years";
import { semestersOf } from "~/api/semesters";

/** The semesters of the school and the one the page is about: the one asked for, else the current one. */
export function useSemester(unit: string, asked: string | null) {
  const query = useQuery({
    queryKey: ["roster", unit, "semesters"],
    queryFn: async () => semestersOf(await readSchoolYears(unit), formatIsoDate(new Date())),
    staleTime: 5 * 60_000,
  });
  const items = query.data?.items ?? [];
  const semester =
    items.find(({ id }) => id === asked) ?? items.find(({ id }) => id === query.data?.current);
  return { query, items, semester };
}
