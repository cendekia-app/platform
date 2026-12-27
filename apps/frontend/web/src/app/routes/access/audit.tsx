import { createFileRoute } from "@tanstack/react-router";

import { AuditPage } from "~/features/audit";
import { policyLabel, policyValueText } from "~/features/settings";
import { useReadPermission, useScopeUnit } from "~/features/shell";

const policy = {
  label: (key: string) => policyLabel(key),
  value: (value: unknown) => policyValueText(value as Parameters<typeof policyValueText>[0]),
};

function AuditRoute() {
  const unit = useScopeUnit();
  const can = {
    read: useReadPermission("audit.entry.read"),
    reads: useReadPermission("audit.sensitive_read.read"),
    export: useReadPermission("audit.entry.export"),
    people: useReadPermission("access.membership.read"),
    grants: useReadPermission("access.support_grant.read"),
  };
  return <AuditPage unit={unit} can={can} policy={policy} />;
}
export const Route = createFileRoute("/access/audit")({ component: AuditRoute });
