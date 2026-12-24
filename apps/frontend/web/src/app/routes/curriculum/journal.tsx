import { formatIsoDate } from "@cendekia/i18n";
import { createFileRoute } from "@tanstack/react-router";
import { useState } from "react";

import { useCanWrite, useScopeUnit } from "~/features/shell";
import { JournalPage } from "~/features/timetable";

const path = "/curriculum/journal";
function JournalRoute() {
  const unit = useScopeUnit();
  const [today] = useState(() => formatIsoDate(new Date()));
  return (
    <JournalPage
      key={unit}
      unit={unit}
      today={today}
      canWrite={useCanWrite(path, "academic.journal.update")}
    />
  );
}
export const Route = createFileRoute("/curriculum/journal")({ component: JournalRoute });
