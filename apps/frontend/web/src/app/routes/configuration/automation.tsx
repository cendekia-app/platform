import { m } from "@cendekia/i18n/messages";
import { createFileRoute } from "@tanstack/react-router";

import { NotFoundScreen } from "~/components/states/not-found-screen";
import { PickUnit } from "~/components/states/pick-unit";
import { RulesPage } from "~/features/search";
import { useScopeUnit, useCanDecide, useIsOffered } from "~/features/shell";

function RulesRoute() {
  const unit = useScopeUnit();
  const manage = useCanDecide("/attendance/students", "search.automation.manage");
  const offered = useIsOffered("/attendance/students");
  if (!unit) return <PickUnit title={m.search_rules()} />;
  if (!offered) return <NotFoundScreen />;
  return <RulesPage key={unit} unit={unit} manage={manage} />;
}

export const Route = createFileRoute("/configuration/automation")({ component: RulesRoute });
