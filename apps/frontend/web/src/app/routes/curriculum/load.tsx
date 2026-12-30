import { createFileRoute } from "@tanstack/react-router";

import { useScopeUnit } from "~/features/shell";
import { LoadPage } from "~/features/timetable";

function LoadRoute() {
  const unit = useScopeUnit();
  return <LoadPage key={unit} unit={unit} />;
}
export const Route = createFileRoute("/curriculum/load")({ component: LoadRoute });
