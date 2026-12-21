import { createFileRoute } from "@tanstack/react-router";

import { UnitProfilePage } from "~/features/master-data";
import { useCanAct, useReadPermission, useScopeUnit } from "~/features/shell";

const path = "/institution/profile";
function ProfileRoute() {
  const unit = useScopeUnit();
  const can = {
    read: useReadPermission("org.unit.read"),
    edit: useCanAct(path, "org.unit.update"),
    upload: useCanAct(path, "document.upload.create"),
    officials: useReadPermission("org.official.read"),
    create: useCanAct(path, "org.official.create"),
    correct: useCanAct(path, "org.official.update"),
    cancel: useCanAct(path, "org.official.cancel"),
    staff: useReadPermission("people.staff.list"),
  };
  return <UnitProfilePage key={JSON.stringify([unit, can])} unit={unit} can={can} />;
}
export const Route = createFileRoute("/institution/profile")({ component: ProfileRoute });
