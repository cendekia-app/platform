import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { createFileRoute, Link } from "@tanstack/react-router";

import {
  useAccountIdentity,
  useCanDecide,
  useIsOffered,
  useReadPermission,
  useScopeUnit,
} from "~/features/shell";
import { SchedulePage } from "~/features/timetable";

const path = "/curriculum/schedule";
function ScheduleRoute() {
  const unit = useScopeUnit();
  const groupsOffered = useIsOffered("/curriculum/groups");
  const readsGroups = useReadPermission("academic.pupil_group.read");
  return (
    <SchedulePage
      key={unit}
      unit={unit}
      canSave={useCanDecide(path, "academic.timetable.update")}
      school={useAccountIdentity().scope}
      {...(groupsOffered && readsGroups
        ? {
            groupsLink: (rombel: string) => (
              <Button asChild size="sm">
                <Link to="/curriculum/groups" search={(now) => ({ ...now, rombel })}>
                  {m.tt_see_groups()}
                </Link>
              </Button>
            ),
          }
        : {})}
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
