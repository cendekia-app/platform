import { m } from "@cendekia/i18n/messages";
import { createFileRoute } from "@tanstack/react-router";

import { NotFoundScreen } from "~/components/states/not-found-screen";
import { PickUnit } from "~/components/states/pick-unit";
import { FollowUpPage } from "~/features/search";
import { useScopeUnit, useCanDecide, useIsOffered, useIsReleased } from "~/features/shell";

function FollowUpRoute() {
  const unit = useScopeUnit();
  const manage = useCanDecide("/attendance/students", "search.follow_up.manage");
  const offered = useIsOffered("/attendance/students");
  const timeline = useIsReleased("search.timeline");
  if (!unit) return <PickUnit title={m.search_tasks()} />;
  if (!offered) return <NotFoundScreen />;
  return <FollowUpPage key={unit} unit={unit} manage={manage} timeline={timeline} />;
}

export const Route = createFileRoute("/attendance/follow-ups")({ component: FollowUpRoute });
