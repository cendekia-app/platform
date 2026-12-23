import { formatDateTime } from "@cendekia/i18n";
import { valueText } from "@cendekia/i18n/audit";
import { m } from "@cendekia/i18n/messages";
import { Notice } from "@cendekia/ui/components/notice";
import { ClockIcon, ShieldCheckIcon } from "@heroicons/react/16/solid";
import { useQuery } from "@tanstack/react-query";

import { chainStatus } from "../hooks/audit-api";

/** Whether the nightly check found the unit's log intact. Silent until known: the list below stands on its own. */
export function ChainLine({ unit }: { unit: string }) {
  const { data } = useQuery({
    queryKey: ["audit-chain", unit],
    queryFn: () => chainStatus(unit),
    gcTime: 0,
  });
  if (!data) return null;
  if (data.breaks.length > 0) {
    const days = new Set(data.breaks.map((item) => valueText("day", item.day ?? item.detectedAt)));
    return (
      <Notice tone="danger" title={m.audit_chain_broken()}>
        {m.audit_chain_broken_dates({ dates: [...days].join(", ") })}
      </Notice>
    );
  }
  return (
    <p className="flex items-center gap-2 text-sm text-muted-foreground">
      {data.lastVerifiedAt ? (
        <ShieldCheckIcon className="size-4 shrink-0 text-success" aria-hidden />
      ) : (
        <ClockIcon className="size-4 shrink-0" aria-hidden />
      )}
      {data.lastVerifiedAt
        ? m.audit_chain_ok({ time: formatDateTime(new Date(data.lastVerifiedAt)) })
        : m.audit_chain_never()}
    </p>
  );
}
