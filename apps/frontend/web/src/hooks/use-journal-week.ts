import { listJournal, type JournalWeek } from "@cendekia/api-client/academic";
import { formatIsoDate } from "@cendekia/i18n";
import { useQuery } from "@tanstack/react-query";

import { json, ok } from "~/api/desk-requests";
import { addDays, joinWeek, weekParts } from "~/lib/week";

import { useSchoolYear } from "./use-school-year";

/** The lessons of a week with their journals. The week decides the school year; one that crosses two years shows both. */
export function useJournalWeek(unit: string, from: string) {
  const to = addDays(from, 6);
  const years = useSchoolYear(unit, null);
  const query = useQuery({
    queryKey: ["academic", unit, "journal", from],
    queryFn: async () =>
      joinWeek(
        await Promise.all(
          weekParts(years.items, from, to).map((part) =>
            ok<JournalWeek>(listJournal(part, json(unit))),
          ),
        ),
        formatIsoDate(new Date()),
      ),
    enabled: !!years.year,
  });
  return { years, query };
}
