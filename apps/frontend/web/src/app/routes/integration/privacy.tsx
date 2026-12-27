import { createFileRoute } from "@tanstack/react-router";

import { PrivacyPage } from "~/features/privacy";
import { useReadPermission, useScopeUnit } from "~/features/shell";

function PrivacyRoute() {
  const unit = useScopeUnit();
  const can = {
    notice: useReadPermission("privacy.notice.read"),
    consent: useReadPermission("privacy.consent.read"),
    recordConsent: useReadPermission("privacy.consent.record"),
    requests: useReadPermission("privacy.request.read"),
    recordRequest: useReadPermission("privacy.request.create"),
    workRequest: useReadPermission("privacy.request.update"),
    refuseRequest: useReadPermission("privacy.request.refuse"),
  };
  return <PrivacyPage unit={unit} can={can} />;
}
export const Route = createFileRoute("/integration/privacy")({ component: PrivacyRoute });
