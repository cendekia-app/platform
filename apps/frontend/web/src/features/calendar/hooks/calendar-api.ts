import {
  createSchoolEvent,
  listSchoolEvents,
  removeSchoolEvent,
  updateSchoolEvent,
  type SchoolEvent,
  type SchoolEventDetails,
} from "@cendekia/api-client/roster";
import { listPolicies, type Policy } from "@cendekia/api-client/setting";
import { useQueries } from "@tanstack/react-query";

import { json, ok } from "~/api/desk-requests";
import { readAll } from "~/api/savings-accounts";
import { readSchoolYears } from "~/api/school-years";

import { fromEvents, fromHolidays, fromYears } from "../model/school-calendar";

const at = (unit: string, version: number) => ({
  headers: { "X-Unit-ID": unit, "If-Match": `"${version}"` },
});

export const eventsKey = (unit: string) => ["school-calendar", unit, "events"];

export const calendarApi = {
  events: (unit: string, from: string, to: string) =>
    readAll<SchoolEvent>((page) => listSchoolEvents({ from, to, limit: 200, ...page }, json(unit))),
  /** The attendance policy decides which days are school days, here as in the register. */
  schoolDays: async (unit: string) => {
    const policies = await readAll<Policy>((page) =>
      listPolicies({ module: "attendance", limit: 200, ...page }, json(unit)),
    );
    const valueOf = (key: string) => policies.find((policy) => policy.key === key)?.value;
    return {
      weekdays: valueOf("attendance.school_week")?.weekdays ?? [],
      holidays: valueOf("attendance.holidays")?.dates ?? [],
    };
  },
  save: (unit: string, key: string, details: SchoolEventDetails, event?: SchoolEvent) =>
    ok<SchoolEvent>(
      event
        ? updateSchoolEvent(event.id, details, at(unit, event.version))
        : createSchoolEvent(details, { headers: { "X-Unit-ID": unit, "Idempotency-Key": key } }),
    ),
  remove: (unit: string, event: SchoolEvent) =>
    ok<SchoolEvent>(removeSchoolEvent(event.id, at(unit, event.version))),
};

/** Everything the calendar shows between two days, each part from the place that decides it. */
export function useCalendar(unit: string, from: string, through: string) {
  const [events, days, years] = useQueries({
    queries: [
      {
        queryKey: [...eventsKey(unit), from, through],
        queryFn: () => calendarApi.events(unit, from, through),
      },
      {
        queryKey: ["school-calendar", unit, "days"],
        queryFn: () => calendarApi.schoolDays(unit),
        staleTime: 60_000,
      },
      {
        queryKey: ["school-calendar", unit, "years"],
        queryFn: () => readSchoolYears(unit),
        staleTime: 60_000,
      },
    ],
  });
  const parts = [events, days, years];
  return {
    isError: parts.some((part) => part.isError),
    error: parts.find((part) => part.error)?.error ?? null,
    refetch: () => Promise.all(parts.filter((part) => part.error).map((part) => part.refetch())),
    data:
      events.data && days.data && years.data
        ? {
            entries: [
              ...fromYears(years.data),
              ...fromHolidays(days.data.holidays),
              ...fromEvents(events.data),
            ],
            weekdays: days.data.weekdays,
            holidays: days.data.holidays,
          }
        : undefined,
  };
}
