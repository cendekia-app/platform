import { createFileRoute } from "@tanstack/react-router";

import { SupportTeachersPage } from "~/features/inclusive";
import { useCanDecide, useScopeUnit } from "~/features/shell";

export const Route = createFileRoute("/inclusive/support-teachers")({
  component: function SupportTeachersRoute() {
    const canWrite = useCanDecide(
      "/inclusive/support-teachers",
      "inclusive.support_teacher.update",
    );
    return <SupportTeachersPage unit={useScopeUnit()} canWrite={canWrite} />;
  },
});
