import { createFileRoute } from "@tanstack/react-router";

import { ProfilePage } from "~/features/governance";
import { useCanWrite } from "~/features/shell";

import { useReader } from "./-reader";

function ProfileRoute() {
  const reader = useReader();
  const canWrite = useCanWrite("/foundation-org/profile", "consolidation.profile.update");
  return reader && <ProfilePage reader={reader} canWrite={canWrite} />;
}

export const Route = createFileRoute("/foundation-org/profile")({ component: ProfileRoute });
