import { createFileRoute } from "@tanstack/react-router";

import { useCanDecide, useReadPermission, useScopeUnit } from "~/features/shell";
import { RolloverPage } from "~/features/year-rollover";

const path = "/people-data/promotion";
function PromotionRoute() {
  const unit = useScopeUnit();
  const can = {
    create: useCanDecide(path, "roster.rollover.create"),
    update: useCanDecide(path, "roster.rollover.update"),
    giveBack: useCanDecide(path, "roster.rollover.rollback"),
    open: useCanDecide(path, "roster.rollover.lock"),
    classes: useReadPermission("roster.class_group.read"),
  };
  return <RolloverPage key={unit} unit={unit} can={can} />;
}
export const Route = createFileRoute("/people-data/promotion")({ component: PromotionRoute });
