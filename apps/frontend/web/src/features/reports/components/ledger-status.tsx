import type { LedgerReconciliation } from "@cendekia/api-client/finance";
import { formatDate, formatNumber, formatTime } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { ListError } from "@cendekia/ui/components/list-state";
import { cn } from "@cendekia/ui/lib/utils";
import { CheckCircleIcon, ClockIcon, ListChecksIcon, WarningIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";

import { isClientError } from "~/api/errors";
import { useActiveUnit } from "~/hooks";
import { useRepositories } from "~/providers/repositories";

const checks = <ListChecksIcon />;

export function LedgerSummary({
  run,
  now,
  detail = false,
}: {
  run: LedgerReconciliation;
  now: number;
  detail?: boolean;
}) {
  const date = run.finishedAt ?? run.startedAt;
  const checked = date ? new Date(date) : null;
  const stale = checked && now - checked.getTime() > 86400000;
  const issue = run.status === "difference" || run.status === "failed";
  const [Icon, ink] = issue
    ? [WarningIcon, "text-destructive"]
    : run.status === "never_run" || stale
      ? [ClockIcon, "text-warning"]
      : [CheckCircleIcon, "text-success"];
  return (
    <div className="space-y-2 text-sm">
      <output className="flex items-start gap-2">
        <Icon aria-hidden="true" weight="fill" className={cn("size-5 shrink-0", ink)} />
        <span>
          {checked &&
            m.ledger_last({
              time: formatDate(checked, { weekday: true }) + " " + formatTime(checked),
            })}{" "}
          {{
            never_run: m.ledger_never,
            ok: m.ledger_ok,
            failed: () => m.ledger_failed() + " " + m.ledger_difference(),
            difference: m.ledger_difference,
          }[run.status]()}{" "}
          {stale && m.ledger_stale()}
        </span>
      </output>
      {detail && <LedgerDetails run={run} issue={issue} />}
    </div>
  );
}
function LedgerDetails({ run, issue }: { run: LedgerReconciliation; issue: boolean }) {
  return (
    <>
      {run.status !== "never_run" && (
        <p className="text-muted-foreground tabular-nums">
          {m.ledger_counts({
            journals: formatNumber(run.journalsChecked ?? 0),
            accounts: formatNumber(run.accountsChecked ?? 0),
            postings: formatNumber(run.postingsChecked ?? 0),
            differences: formatNumber(run.differenceCount ?? 0),
          })}
        </p>
      )}
      {issue && run.runId && <p className="wrap-anywhere">{m.ledger_contact({ id: run.runId })}</p>}
    </>
  );
}
export function LedgerStatus({ detail = false, allowed }: { detail?: boolean; allowed: boolean }) {
  const [unit] = useActiveUnit();
  const { ledger } = useRepositories();
  const enabled = allowed && !!unit;
  const query = useQuery({
    queryKey: ["ledger-status", unit],
    queryFn: ({ signal }) => ledger.latest(unit ?? "", signal),
    enabled,
    retry: false,
    refetchInterval: 60000,
  });
  const hidden = !enabled || (isClientError(query.error) && query.error.status === 403);
  if (hidden) return null;
  const body = query.isError ? (
    <ListError message={m.ledger_error()} onRetry={() => void query.refetch()} />
  ) : query.data ? (
    <LedgerSummary run={query.data} now={query.dataUpdatedAt} detail={detail} />
  ) : (
    <output>{m.ledger_loading()}</output>
  );
  if (!detail)
    return query.data && !query.isError ? (
      <Link
        search={true}
        to="/bookkeeping/reconciliation"
        className="block rounded-xl bg-card px-5 py-4 shadow-card transition-shadow outline-none hover:shadow-raised focus-visible:shadow-focus"
      >
        {body}
      </Link>
    ) : (
      body
    );
  return (
    <Card>
      <CardHeader icon={checks} title={m.ledger_title()} />
      <div className="px-5 pb-5">{body}</div>
    </Card>
  );
}
