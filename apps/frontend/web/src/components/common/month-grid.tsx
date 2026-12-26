import { cn } from "@cendekia/ui/lib/utils";

const WEEKDAYS = ["Sen", "Sel", "Rab", "Kam", "Jum", "Sab", "Min"] as const;
const EMPTY_MARKS: Record<number, number> = {};
const EMPTY_TONE: Record<number, "off" | "warn" | "good"> = {};

/**
 * A month as a grid, Monday first. `marks` puts up to 3 dots under a day (events, absences) and
 * `tone` colours the day itself for states such as holidays; `today` gets the ink fill.
 */
export function MonthGrid({
  year,
  month,
  today,
  marks = EMPTY_MARKS,
  tone = EMPTY_TONE,
  label,
}: {
  year: number;
  month: number;
  today?: number;
  marks?: Record<number, number>;
  tone?: Record<number, "off" | "warn" | "good">;
  label: string;
}) {
  const first = (new Date(year, month, 1).getDay() + 6) % 7;
  const days = new Date(year, month + 1, 0).getDate();
  const totalCells = Math.ceil((first + days) / 7) * 7;
  const weeks = Array.from({ length: totalCells / 7 }, (_, w) =>
    Array.from({ length: 7 }, (__, c) => {
      const day = w * 7 + c - first + 1;
      return day >= 1 && day <= days ? day : null;
    }),
  );

  return (
    <table aria-label={label} className="grid grid-cols-7 gap-1 text-center text-sm">
      <thead className="contents">
        <tr className="contents">
          {WEEKDAYS.map((d) => (
            <th key={d} scope="col" className="pb-1 text-xs font-normal text-faint-foreground">
              {d}
            </th>
          ))}
        </tr>
      </thead>
      <tbody className="contents">
        {weeks.map((week, w) => (
          // oxlint-disable-next-line react/no-array-index-key -- calendar weeks indexed within month
          <tr key={w} className="contents">
            {week.map((d, c) => (
              <MonthDayCell
                key={d ?? `empty-${w}-${c}`}
                day={d}
                isToday={d !== null && d === today}
                markCount={d ? (marks[d] ?? 0) : 0}
                tone={d ? tone[d] : undefined}
              />
            ))}
          </tr>
        ))}
      </tbody>
    </table>
  );
}

function MonthDayCell({
  day,
  isToday,
  markCount,
  tone,
}: {
  day: number | null;
  isToday: boolean;
  markCount: number;
  tone?: "off" | "warn" | "good";
}) {
  const dotCls = isToday ? "bg-primary-foreground" : "bg-primary";
  return (
    <td
      aria-current={isToday ? "date" : undefined}
      aria-label={day && markCount > 0 ? `${day}, ${markCount} agenda` : undefined}
      className={cn(
        "relative flex h-9 items-center justify-center rounded-md tabular",
        !day && "invisible",
        isToday && "bg-primary font-semibold text-primary-foreground",
        !isToday && tone === "off" && "bg-hatch text-faint-foreground",
        !isToday && tone === "warn" && "bg-warning-soft text-warning-ink",
        !isToday && tone === "good" && "bg-primary-soft text-primary-ink",
      )}
    >
      {day}
      {day && markCount > 0 ? (
        <span aria-hidden className="absolute bottom-1 flex gap-0.5">
          {Array.from({ length: Math.min(3, markCount) }, (_, k) => (
            <span key={k} className={cn("size-1 rounded-full", dotCls)} />
          ))}
        </span>
      ) : null}
    </td>
  );
}
