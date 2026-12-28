import { createFileRoute } from "@tanstack/react-router";

import { MealsPage } from "~/features/meals";
import { useCanAct, useIsReleased, useReadPermission, useScopeUnit } from "~/features/shell";
import { useShell } from "~/features/shell/hooks/use-shell";

const path = "/meals/servings";
function Meals() {
  const allergy = useReadPermission("meals.allergy.read"),
    health = useReadPermission("people.sensitive_biodata.read"),
    released = useIsReleased("people.biodata");
  const can = {
    create: useCanAct(path, "meals.service.create"),
    revise: useCanAct(path, "meals.service.update"),
    cancel: useCanAct(path, "meals.service.cancel"),
    receive: useCanAct(path, "meals.receipt.create"),
    distribute: useCanAct(path, "meals.handoff.update"),
    finish: useCanAct(path, "meals.service.close"),
    allergies: allergy && health && released,
  };
  return <MealsPage unit={useScopeUnit()} account={useShell().workspace?.accountId} can={can} />;
}
export const Route = createFileRoute("/meals/servings")({ component: Meals });
