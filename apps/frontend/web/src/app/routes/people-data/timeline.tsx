import { m } from "@cendekia/i18n/messages";
import { createFileRoute } from "@tanstack/react-router";

import { PickUnit } from "~/components/states/pick-unit";
import { TimelinePage } from "~/features/search";
import { useScopeUnit } from "~/features/shell";

function TimelineRoute() {
  const unit = useScopeUnit();
  if (!unit) return <PickUnit title={m.search_timeline()} />;
  return <TimelinePage key={unit} unit={unit} />;
}

export const Route = createFileRoute("/people-data/timeline")({ component: TimelineRoute });
