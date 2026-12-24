import { createFileRoute } from "@tanstack/react-router";

import { AnnouncementsPage } from "~/features/announcements";
import { useAccountIdentity, useCanDecide, useCanWrite, useScopeUnit } from "~/features/shell";

const path = "/messaging/announcements";
function AnnouncementsRoute() {
  const unit = useScopeUnit();
  const { scope } = useAccountIdentity();
  const everyone = useCanDecide(path, "communication.announcement.create");
  const own = useCanWrite(path, "communication.announcement.create");
  return (
    <AnnouncementsPage
      key={unit}
      unit={unit}
      school={unit ? scope : ""}
      can={{ write: everyone || own, everyone }}
    />
  );
}
export const Route = createFileRoute("/messaging/announcements")({ component: AnnouncementsRoute });
