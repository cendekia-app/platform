import type { Timetable } from "@cendekia/api-client/academic";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Fragment } from "react";

import { PrintJob } from "~/components/documents/paper";
import { dayName } from "~/lib/week";

import { shown } from "../model/hours";
import { gridRows, lessonsIn, ownTime, slot, type WeekSheet } from "../model/schedule";

/** Timetables for the wall, one landscape sheet each. Subjects are named in words, so a black and white printer will do. */
export function SchedulePrint({
  school,
  year,
  timetable,
  sheets,
  onDone,
}: {
  school: string;
  year: string;
  timetable: Timetable;
  sheets: readonly WeekSheet[];
  onDone: () => void;
}) {
  const { days } = timetable.hours;
  return (
    <PrintJob onDone={onDone}>
      {sheets.map((sheet) => (
        <article key={sheet.key} className="doc-sheet doc-a4-landscape doc-font-arial">
          <header className="mb-3 text-center">
            <h1 className="font-bold">{m.tt_print_title({ name: sheet.name })}</h1>
            <p className="doc-text-small">
              {school} · {m.tt_print_year({ year })}
            </p>
          </header>
          <table className="doc-schedule">
            <thead>
              <tr>
                <th scope="col">{m.tt_hour_column()}</th>
                {days.map(({ weekday }) => (
                  <th key={weekday} scope="col">
                    {dayName(weekday)}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody>
              {gridRows(timetable).map((row) => (
                <tr key={row.number}>
                  <th scope="row">
                    {formatNumber(row.number)}
                    <small>
                      {shown(row.startsAt)}–{shown(row.endsAt)}
                    </small>
                  </th>
                  {days.map((day) => {
                    const hour = lessonsIn(day.hours).find(({ number }) => number === row.number);
                    const tiles = sheet.tiles.get(slot(day.weekday, row.number)) ?? [];
                    return (
                      <td key={day.weekday} className={hour ? undefined : "doc-schedule-none"}>
                        {tiles.map((tile) => (
                          <Fragment key={`${tile.title} ${tile.sub}`}>
                            <strong>{tile.title}</strong>
                            <small>{tile.sub}</small>
                          </Fragment>
                        ))}
                        {hour && ownTime(hour, row) && (
                          <small>
                            {shown(hour.startsAt)}–{shown(hour.endsAt)}
                          </small>
                        )}
                      </td>
                    );
                  })}
                </tr>
              ))}
            </tbody>
          </table>
        </article>
      ))}
    </PrintJob>
  );
}
