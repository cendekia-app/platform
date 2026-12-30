import { m } from "@cendekia/i18n/messages";
import { CalendarIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";

import { dayName } from "~/lib/week";

import { childTimetableQuery } from "../hooks/child-api";
import { clock } from "../model/wording";
import { PartCard } from "./part-card";

/** The week of the child's class, with only the child's own group in a divided hour (spec 0035 FR-016). */
export function ChildTimetable({ child }: { child: string }) {
  const query = useQuery(childTimetableQuery(child));
  return (
    <PartCard title={m.fw_title()} icon={<CalendarIcon />} query={query} only>
      {({ days }) => (
        <div className="flex flex-col gap-4">
          {days
            .filter(({ lessons }) => lessons.length > 0)
            .map(({ weekday, lessons }) => (
              <section key={weekday} aria-label={dayName(weekday)}>
                <h3 className="font-medium">{dayName(weekday)}</h3>
                <ul className="divide-y divide-border text-sm">
                  {lessons.map((lesson) => (
                    <li key={lesson.hour} className="flex gap-3 py-2">
                      <span className="shrink-0 text-muted-foreground tabular">
                        {clock(lesson.startsAt)}–{clock(lesson.endsAt)}
                      </span>
                      <span className="min-w-0 wrap-anywhere">
                        {[
                          lesson.subjectName,
                          lesson.groupName,
                          lesson.room,
                          lesson.change &&
                            {
                              vacant: m.cv_family_vacant,
                              substitute: m.cv_substitute,
                              swap: m.cv_family_swap,
                            }[lesson.change](),
                        ]
                          .filter(Boolean)
                          .join(" · ")}
                      </span>
                    </li>
                  ))}
                </ul>
              </section>
            ))}
        </div>
      )}
    </PartCard>
  );
}
