import { useQuery } from "@tanstack/react-query";

import { gradingApi, keys } from "./grading-api";

/** The semesters of the school and the one the page is about: the one asked for, else the current one. */
export function useSemester(unit: string, asked: string | null) {
  const query = useQuery({
    queryKey: keys.semesters(unit),
    queryFn: () => gradingApi.semesters(unit),
    staleTime: 5 * 60_000,
  });
  const items = query.data?.items ?? [];
  const semester =
    items.find(({ id }) => id === asked) ?? items.find(({ id }) => id === query.data?.current);
  return { query, items, semester };
}
