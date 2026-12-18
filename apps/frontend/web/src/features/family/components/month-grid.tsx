import { cn } from "@cendekia/ui/lib/utils";

const WEEKDAYS = ["Sen", "Sel", "Rab", "Kam", "Jum", "Sab", "Min"];
const EMPTY_MARKS: Record<number, number> = {};
const EMPTY_TONE: Record<number, "off" | "warn" | "good"> = {};

/**
 * A month as a grid, Monday first. `marks` puts dots under a day and `tone` colours the day for
 * attendance states; `today` gets the primary fill.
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
  const cells: (number | null)[] = [
    ...Array.from<null>({ length: first }).fill(null),
    ...Array.from({ length: days }, (_unused, index) => index + 1),
  ];
  const weekCount = Math.ceil(cells.length / 7);
  const weeks = Array.from({ length: weekCount }, (_unused, weekIndex) => ({
    id: `w-${String(year)}-${String(month)}-${String(weekIndex)}`,
    days: cells.slice(weekIndex * 7, weekIndex * 7 + 7),
  }));

  return (
    <table
      aria-label={label}
      className="w-full border-separate border-spacing-1 text-center text-sm"
    >
      <thead>
        <tr>
          {WEEKDAYS.map((day) => (
            <th key={day} scope="col" className="pb-1 text-xs font-normal text-faint-foreground">
              {day}
            </th>
          ))}
        </tr>
      </thead>
      <tbody>
        {weeks.map((week) => (
          <tr key={week.id}>
            {week.days.map((day, idx) => (
              <td
                key={`${week.id}-${WEEKDAYS[idx]}`}
                aria-current={day === today ? "date" : undefined}
                className={cn(
                  "relative h-9 rounded-md tabular",
                  !day && "invisible",
                  day === today && "bg-primary font-semibold text-primary-foreground",
                  day !== today &&
                    day !== null &&
                    tone[day] === "off" &&
                    "bg-muted/60 text-faint-foreground",
                  day !== today &&
                    day !== null &&
                    tone[day] === "warn" &&
                    "bg-warning-soft text-warning-ink",
                  day !== today &&
                    day !== null &&
                    tone[day] === "good" &&
                    "bg-primary-soft text-primary-ink",
                )}
              >
                {day}
                {day && marks[day] ? (
                  <span className="absolute inset-x-0 bottom-1 flex justify-center gap-0.5">
                    {Array.from({ length: Math.min(3, marks[day]) }, (_dot, dotIdx) => (
                      <span
                        key={`${String(day)}-d-${String(dotIdx)}`}
                        className={cn(
                          "size-1 rounded-full",
                          day === today ? "bg-primary-foreground" : "bg-primary",
                        )}
                      />
                    ))}
                  </span>
                ) : null}
              </td>
            ))}
          </tr>
        ))}
      </tbody>
    </table>
  );
}
