import type { SchoolEvent } from "@cendekia/api-client/roster";
import { formatIsoDate } from "@cendekia/i18n";
import { shift, weekday } from "@cendekia/ui/lib/calendar";
import { http, HttpResponse } from "msw";

export const demoCalendarHandlers = [
  http.get("*/api/v1/roster/school-events", ({ request }) => {
    const params = new URL(request.url).searchParams;
    const from = params.get("from");
    const to = params.get("to");
    const today = formatIsoDate(new Date());
    const monday = shift(today, { days: 7 - weekday(today) });
    const thursday = shift(monday, { days: 3 });
    const events: SchoolEvent[] = [
      {
        id: "420f4e88-7ab8-4a17-a518-cb30d3231c8e",
        kind: "exam",
        title: "Ulangan Matematika",
        startsOn: monday,
        endsOn: monday,
        note: "",
        version: 1,
      },
      {
        id: "ba89498a-a805-428c-a56b-360d2ec5c69c",
        kind: "meeting",
        title: "Rapat orang tua murid",
        startsOn: thursday,
        endsOn: thursday,
        note: "",
        version: 1,
      },
    ];
    const items = events.filter(
      (event) => (!from || event.endsOn >= from) && (!to || event.startsOn <= to),
    );
    return HttpResponse.json({ items });
  }),
];
