import { formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { shift } from "@cendekia/ui/lib/calendar";
import { CalendarDotsIcon } from "@phosphor-icons/react";
import { useState } from "react";

import { useCalendar } from "../hooks/calendar-api";
import { within } from "../model/school-calendar";
import { EntryList } from "./entry-list";

const icon = <CalendarDotsIcon />;

/** The next two weeks of the school calendar. Without anything planned the card is left out. */
export function ComingUp({ unit }: { unit: string }) {
  const [today] = useState(() => formatIsoDate(new Date()));
  const through = shift(today, { days: 13 });
  const { data } = useCalendar(unit, today, through);
  const entries = data ? within(data.entries, today, through) : [];
  if (entries.length === 0) return null;
  return (
    <Card>
      <CardHeader icon={icon} title={m.dashboard_two_weeks()} />
      <EntryList entries={entries.slice(0, 6)} />
    </Card>
  );
}
