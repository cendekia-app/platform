import { createFileRoute } from "@tanstack/react-router";

import { PoliciesPage } from "~/features/governance";
import { useCanWrite } from "~/features/shell";

import { useReader } from "./-reader";

const path = "/foundation-org/policies";

function PoliciesRoute() {
  const reader = useReader();
  const can = {
    write: useCanWrite(path, "consolidation.policies.create"),
    issue: useCanWrite(path, "consolidation.policies.publish"),
    confirm: useCanWrite(path, "consolidation.policies.confirm"),
  };
  return reader && <PoliciesPage reader={reader} can={can} />;
}

export const Route = createFileRoute("/foundation-org/policies")({ component: PoliciesRoute });
