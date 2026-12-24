import { listJournal, type JournalWeek } from "@cendekia/api-client/academic";
import { useQuery } from "@tanstack/react-query";

import { json, ok } from "~/api/desk-requests";
import { addDays } from "~/lib/week";

import { useSchoolYear } from "./use-school-year";

/** The lessons of a week with their journals. The week decides the school year, so last year's open too. */
export function useJournalWeek(unit: string, from: string) {
  const to = addDays(from, 6);
  const found = useSchoolYear(unit, null);
  const covering = found.items.find(({ startsOn, endsOn }) => startsOn <= to && endsOn >= from);
  const years = { ...found, year: covering ?? found.year };
  const schoolYearId = years.year?.id ?? "";
  const query = useQuery({
    queryKey: ["academic", unit, "journal", schoolYearId, from],
    queryFn: () => ok<JournalWeek>(listJournal({ schoolYearId, from, to }, json(unit))),
    enabled: schoolYearId !== "",
  });
  return { years, query };
}
