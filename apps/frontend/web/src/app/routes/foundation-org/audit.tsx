import { createFileRoute } from "@tanstack/react-router";

import { AuditsPage } from "~/features/governance";
import { useCanWrite } from "~/features/shell";

import { useReader } from "./-reader";

const path = "/foundation-org/audit";

function AuditRoute() {
  const reader = useReader();
  const can = {
    write: useCanWrite(path, "consolidation.audit.create"),
    answer: useCanWrite(path, "consolidation.audit.answer"),
  };
  return reader && <AuditsPage reader={reader} can={can} />;
}

export const Route = createFileRoute("/foundation-org/audit")({ component: AuditRoute });
