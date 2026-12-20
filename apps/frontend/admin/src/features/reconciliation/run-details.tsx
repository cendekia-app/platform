import type { ReconciliationRun } from "@cendekia/api-client/finance";
import { formatDateTime, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";

export const outcomes = { ok: m.runs_ok, difference: m.runs_difference, failed: m.runs_failed };
const checks = {
  balance_mismatch: m.runs_balance_mismatch,
  negative_balance: m.runs_negative_balance,
  journal_unbalanced: m.runs_journal_unbalanced,
  journal_too_few_postings: m.runs_journal_too_few_postings,
  balance_chain_broken: m.runs_balance_chain_broken,
  reversal_mismatch: m.runs_reversal_mismatch,
};

export function Run({ run }: { run: ReconciliationRun }) {
  return (
    <details className="rounded-xl border bg-card p-4 text-sm wrap-anywhere">
      <summary className="cursor-pointer">
        <strong>
          {outcomes[run.status]()} · {m.runs_summary({ count: run.differenceCount })}
        </strong>
        <span className="mt-1 block">
          {m.runs_unit()} {run.unitId}
        </span>
        <span className="block text-muted-foreground tabular-nums">
          {formatDateTime(new Date(run.startedAt))} –{" "}
          {run.finishedAt ? formatDateTime(new Date(run.finishedAt)) : "—"} WIB
        </span>
      </summary>
      <p className="mt-3">
        {m.ledger_counts({
          accounts: run.accountsChecked,
          journals: run.journalsChecked,
          postings: run.postingsChecked,
          differences: run.differenceCount,
        })}
      </p>
      {run.failureReason && <code>{run.failureReason}</code>}
      <ul className="divide-y">
        {run.differences.map((d) => (
          <li
            key={[d.check, d.journalId, d.accountId, d.postingId].join("/")}
            className="grid gap-1 py-3 tabular-nums"
          >
            <strong>{checks[d.check]()}</strong>
            {d.journalId && (
              <span>
                {m.runs_journal()} {d.journalId}
              </span>
            )}
            {d.accountId && (
              <span>
                {m.runs_account()} {d.accountId}
              </span>
            )}
            {d.postingId && (
              <span>
                {m.runs_posting()} {d.postingId}
              </span>
            )}
            {d.amountOutOfRange && <span>{m.runs_amount_out_of_range()}</span>}
            {d.expected != null && (
              <span>{m.runs_expected({ amount: formatRupiah(d.expected) })}</span>
            )}
            {d.actual != null && <span>{m.runs_actual({ amount: formatRupiah(d.actual) })}</span>}
          </li>
        ))}
      </ul>
      <a
        className="inline-flex min-h-11 items-center underline"
        href="https://github.com/cendekia-app/platform/blob/develop/docs/runbooks/ledger-difference.md"
      >
        {m.runs_guide()}
      </a>
    </details>
  );
}
