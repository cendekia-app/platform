import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { createFileRoute, Link } from "@tanstack/react-router";

import { useCanDecide, useScopeUnit } from "~/features/shell";
import { SchedulePage } from "~/features/timetable";

const path = "/curriculum/schedule";
function ScheduleRoute() {
  const unit = useScopeUnit();
  return (
    <SchedulePage
      key={unit}
      unit={unit}
      canSave={useCanDecide(path, "academic.timetable.update")}
      hoursLink={
        <Button asChild variant="primary">
          <Link to="/institution/hours" search={(now) => now}>
            {m.tt_set_hours()}
          </Link>
        </Button>
      }
    />
  );
}
export const Route = createFileRoute("/curriculum/schedule")({ component: ScheduleRoute });
