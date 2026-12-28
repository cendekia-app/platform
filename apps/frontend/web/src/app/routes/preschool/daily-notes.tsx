import { createFileRoute } from "@tanstack/react-router";

import { DiaryPage } from "~/features/preschool";
import { useScopeUnit } from "~/features/shell";

export const Route = createFileRoute("/preschool/daily-notes")({
  component: function DailyNotesRoute() {
    return <DiaryPage unit={useScopeUnit()} />;
  },
});
