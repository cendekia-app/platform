import { m } from "@cendekia/i18n/messages";
import { cn } from "@cendekia/ui/lib/utils";

const WEEKDAYS = [
  m.portal_mon(),
  m.portal_tue(),
  m.portal_wed(),
  m.portal_thu(),
  m.portal_fri(),
  m.portal_sat(),
  m.portal_sun(),
];
const toneClasses = {
  off: "bg-muted/60 text-faint-foreground",
  warn: "bg-warning-soft text-warning-ink",
  good: "bg-primary-soft text-primary-ink",
};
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

  const states = {
    good: { mark: "✓", label: m.portal_present() },
    warn: { mark: "!", label: m.portal_absent() },
    off: { mark: "–", label: m.portal_day_off() },
  };
  return (
    <table
      aria-label={label}
      className="w-full border-separate border-spacing-1 text-center text-sm"
    >
      <caption className="caption-bottom text-xs text-muted-foreground">
        {Object.values(states).map(({ mark, label: stateLabel }) => (
          <span key={mark} className="mx-1">
            {mark} {stateLabel}
          </span>
        ))}
      </caption>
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
                aria-label={day && tone[day] ? `${day} ${states[tone[day]].label}` : undefined}
                className={cn(
                  "relative h-9 rounded-md tabular",
                  !day && "invisible",
                  day === today && "bg-primary font-semibold text-primary-foreground",
                  day !== today && day && tone[day] && toneClasses[tone[day]],
                )}
              >
                {day}
                {day && tone[day] && (
                  <span className="block text-xs" aria-hidden>
                    {states[tone[day]].mark}
                  </span>
                )}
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
