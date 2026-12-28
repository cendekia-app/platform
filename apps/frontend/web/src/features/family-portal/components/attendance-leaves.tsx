import type { ChildDay } from "@cendekia/api-client/attendance";
import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { getLocale } from "@cendekia/i18n/runtime";
import { Badge } from "@cendekia/ui/components/badge";
import { cn } from "@cendekia/ui/lib/utils";

import { recentDays } from "../model/attendance-book";
import { dayMark } from "../model/wording";

export function AttendanceLeaves({ days }: { days: ChildDay[] }) {
  const single = days.length === 1;
  const sameMonth = days[0]?.day.slice(0, 7) === days.at(-1)?.day.slice(0, 7);
  const fiveDays = days.length === recentDays;
  const short = new Intl.DateTimeFormat(getLocale(), {
    timeZone: "UTC",
    day: "numeric",
    ...(sameMonth ? { weekday: "short" } : { month: "short" }),
  });
  return (
    <ol className={cn("flex flex-wrap gap-x-1 gap-y-2", fiveDays && "-mx-3 @xs:mx-0")}>
      {days.map((mark) => {
        const date = new Date(mark.day);
        const full = formatDate(date, { weekday: true });
        const title = mark.status === "alpa" ? m.presence_unexcused() : dayMark(mark).label;
        return (
          <li
            key={mark.day}
            aria-label={full + ", " + title}
            className={cn(
              "flex flex-1 items-center",
              single ? "justify-between gap-3" : "flex-col gap-1",
              fiveDays && "basis-1/4 @2xs:basis-0",
            )}
          >
            <time dateTime={mark.day} className="text-sm font-medium tabular">
              {single ? full : short.format(date)}
            </time>
            <DayStatus mark={mark} />
          </li>
        );
      })}
    </ol>
  );
}

/** Use the same mark on recent days and older rows. */
export function DayStatus({ mark }: { mark: ChildDay }) {
  const { label, tone } = dayMark(mark);
  return (
    <Badge tone={tone}>
      {mark.status === "alpa" && <span className="sr-only">{m.presence_unexcused()} </span>}
      {label}
    </Badge>
  );
}
