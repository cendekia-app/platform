import { listQuotaChecks, type Agreement, type QuotaCheck } from "@cendekia/api-client/entitlement";
import { formatDate, formatDateTime, formatIsoDate, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { FactGrid } from "@cendekia/ui/components/detail-header";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { AgreementBadge } from "~/components/agreement-badge";
import { DetailSheet, Section } from "~/components/detail-sheet";
import { agreementState } from "~/lib/agreement-state";
import { ok, readOptions } from "~/lib/console-api";
import { useDirectory } from "~/lib/directory";
import { usePlans } from "~/lib/use-plans";

import { AgreementForm } from "./agreement-form";
import { AgreementModules } from "./agreement-modules";

/** One licence in full: its terms, the modules it turns on per school, and the times its quota was tested. */
export function AgreementSheet({
  agreement,
  onClose,
}: {
  agreement: Agreement;
  onClose: () => void;
}) {
  const { planName } = usePlans();
  const [editing, setEditing] = useState(false);
  const { nameOf } = useDirectory();
  const [today] = useState(() => formatIsoDate(new Date()));
  const state = agreementState(agreement, today);
  return (
    <DetailSheet
      title={agreement.reference}
      status={<AgreementBadge state={state} />}
      onClose={onClose}
      actions={<Button onClick={() => setEditing(true)}>{m.console_agreement_edit()}</Button>}
    >
      <FactGrid
        className="@lg:grid-cols-1"
        items={[
          { label: m.console_foundation(), value: nameOf(agreement.foundationId) },
          { label: m.prepaid_plan(), value: planName(agreement.planCode) },
          { label: m.console_quota(), value: formatNumber(agreement.studentQuota) },
          { label: m.console_starts(), value: formatDate(new Date(agreement.startsOn)) },
          { label: m.console_ends(), value: formatDate(new Date(agreement.endsOn)) },
          ...(agreement.note ? [{ label: m.console_note(), value: agreement.note }] : []),
        ]}
      />
      <AgreementModules agreement={agreement} />
      <QuotaChecks agreement={agreement} />
      {editing && <AgreementForm agreement={agreement} onClose={() => setEditing(false)} />}
    </DetailSheet>
  );
}

/** The last times a school tried to add students against the quota. */
function QuotaChecks({ agreement }: { agreement: Agreement }) {
  const { nameOf } = useDirectory();
  const checks = useQuery({
    queryKey: ["quota-checks", agreement.id],
    queryFn: () => ok(listQuotaChecks(agreement.id, { limit: 5 }, readOptions)),
  });
  const rows: QuotaCheck[] = checks.data?.items ?? [];
  if (!rows.length) return null;
  return (
    <Section title={m.console_quota_checks()}>
      <ul className="divide-y text-sm">
        {rows.map((row) => (
          <li key={row.id} className="flex items-center gap-3 py-2.5">
            <span className="grid min-w-0 flex-1">
              <span className="truncate">{nameOf(row.unitId)}</span>
              <span className="text-xs text-muted-foreground tabular">
                {formatDateTime(new Date(row.checkedAt))} ·{" "}
                {m.console_quota_adding({
                  active: formatNumber(row.activeCount),
                  adding: formatNumber(row.adding),
                })}
              </span>
            </span>
            <Badge tone={row.allowed ? "success" : "danger"}>
              {row.allowed ? m.console_quota_ok() : m.console_quota_refused()}
            </Badge>
          </li>
        ))}
      </ul>
    </Section>
  );
}
