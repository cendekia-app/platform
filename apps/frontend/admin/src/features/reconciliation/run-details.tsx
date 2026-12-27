import type { ReconciliationRun } from "@cendekia/api-client/finance";
import { formatDateTime, formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { FactGrid } from "@cendekia/ui/components/detail-header";

export const outcomes = { ok: m.runs_ok, difference: m.runs_difference, failed: m.runs_failed };
const checks = {
  balance_mismatch: m.runs_balance_mismatch,
  negative_balance: m.runs_negative_balance,
  journal_unbalanced: m.runs_journal_unbalanced,
  journal_too_few_postings: m.runs_journal_too_few_postings,
  balance_chain_broken: m.runs_balance_chain_broken,
  reversal_mismatch: m.runs_reversal_mismatch,
};

const keep = (id: string) => id;

/** One night's check in full. `nameOf` turns the school's id into its name. */
export function Run({
  run,
  nameOf = keep,
}: {
  run: ReconciliationRun;
  nameOf?: (id: string) => string;
}) {
  return (
    <div className="flex flex-col gap-6 text-sm wrap-anywhere">
      <FactGrid
        className="@lg:grid-cols-1"
        items={[
          { label: m.console_unit(), value: nameOf(run.unitId) },
          { label: m.console_run_started(), value: formatDateTime(new Date(run.startedAt)) },
          {
            label: m.console_run_finished(),
            value: run.finishedAt ? formatDateTime(new Date(run.finishedAt)) : m.console_not_yet(),
          },
          { label: m.console_run_accounts(), value: formatNumber(run.accountsChecked) },
          { label: m.console_run_journals(), value: formatNumber(run.journalsChecked) },
          { label: m.console_run_postings(), value: formatNumber(run.postingsChecked) },
          ...(run.failureReason
            ? [{ label: m.console_run_failure(), value: run.failureReason }]
            : []),
        ]}
      />
      {run.differences.length > 0 && (
        <section className="flex flex-col gap-3">
          <h3 className="font-semibold">{m.runs_summary({ count: run.differenceCount })}</h3>
          <ul className="divide-y">
            {run.differences.map((d) => (
              <li
                key={[d.check, d.journalId, d.accountId, d.postingId].join("/")}
                className="grid gap-1 py-3 tabular-nums"
              >
                <strong className="font-medium">{checks[d.check]()}</strong>
                {d.expected != null && (
                  <span>{m.runs_expected({ amount: formatRupiah(d.expected) })}</span>
                )}
                {d.actual != null && (
                  <span>{m.runs_actual({ amount: formatRupiah(d.actual) })}</span>
                )}
                {d.amountOutOfRange && <span>{m.runs_amount_out_of_range()}</span>}
                {(
                  [
                    [m.runs_journal, d.journalId],
                    [m.runs_account, d.accountId],
                    [m.runs_posting, d.postingId],
                  ] as const
                ).map(
                  ([label, id]) =>
                    id && (
                      <span key={id} className="text-xs text-muted-foreground">
                        {label()} <code className="font-mono">{id}</code>
                      </span>
                    ),
                )}
              </li>
            ))}
          </ul>
        </section>
      )}
      {run.status !== "ok" && (
        <Button asChild className="w-fit">
          <a
            target="_blank"
            rel="noreferrer"
            href="https://github.com/cendekia-app/platform/blob/develop/docs/runbooks/ledger-difference.md"
          >
            {m.runs_guide()}
          </a>
        </Button>
      )}
    </div>
  );
}
