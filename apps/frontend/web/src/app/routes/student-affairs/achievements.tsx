import { createFileRoute } from "@tanstack/react-router";

import { AchievementsPage } from "~/features/affairs";
import { useCanWrite, useScopeUnit } from "~/features/shell";

const path = "/student-affairs/achievements";
function AchievementsRoute() {
  const canWrite = useCanWrite(path, "affairs.achievement.update");
  return <AchievementsPage unit={useScopeUnit()} canWrite={canWrite} />;
}
export const Route = createFileRoute("/student-affairs/achievements")({
  component: AchievementsRoute,
});
