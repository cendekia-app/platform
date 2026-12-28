import type { GatewayIssue, GatewayReconciliation } from "@cendekia/api-client/finance";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { ArrowClockwiseIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { useState } from "react";

import { allPages } from "~/api/all-pages";
import { errorMessage } from "~/api/errors";
import { ListState, Pager } from "~/components/directory/directory-card";
import { Facts } from "~/components/display/fact-list";
import { momentText, shortPlainDay } from "~/lib/day-text";

import { gatewayChecks } from "../hooks/fees-api";
import { heldAfterReturns } from "../model/refund";
import { useListView } from "./fee-list";
import { ReportForm } from "./settlements-panel";

const states = {
  matched: { label: m.fee_check_ok, tone: "success" },
  incomplete: { label: m.fee_check_missing, tone: "warning" },
  review: { label: m.fee_check_review, tone: "danger" },
} as const;
const issueHelp = {
  journal: m.fee_check_journal,
  receipt: m.fee_check_receipt,
  payment: m.fee_check_payment,
  unbatched: m.fee_check_unbatched,
  withholding: m.fee_check_withheld,
  unconfirmed: m.fee_check_unconfirmed,
  bank: m.fee_check_bank,
  statement: m.fee_check_statement,
  disputed: m.fee_check_disputed,
  conflict: m.fee_check_conflict,
  refund: m.fee_check_refund,
  fee: m.fee_check_fee,
  net: m.fee_check_net,
};
function explain(issue: GatewayIssue) {
  if (issue.kind === "bank" && issue.observed == null) return m.fee_check_waiting();
  return issueHelp[issue.kind]();
}
const source = (r: GatewayReconciliation) =>
  r.source === "nightly" ? m.fee_check_nightly() : m.fee_check_retry();

export async function gatewayCheckTable(unit: string, history: boolean) {
  const items = await allPages((cursor) => gatewayChecks(unit, history, cursor));
  return {
    header: [
      m.fee_check_through(),
      m.fee_check_time(),
      m.fee_check_source(),
      m.fee_status(),
      m.fee_online_amount(),
      m.fee_online_applied(),
      m.fee_online_refund_amount(),
      m.fee_online_gross(),
      m.fee_online_cost(),
      m.fee_online_withheld(),
      m.fee_online_net(),
      m.fee_check_count(),
      m.fee_check_details(),
    ],
    rows: items.map((r) => [
      shortPlainDay(r.throughOn),
      momentText(r.checkedAt),
      source(r),
      states[r.status].label(),
      r.captured,
      r.applied,
      r.refunded,
      r.gross,
      r.cost,
      r.withheld,
      r.bank,
      r.issueCount,
      r.issues
        .map((i) => [explain(i), i.reference, i.wanted ?? "", i.observed ?? ""].join(" "))
        .join("\n"),
    ]),
    text: [0, 1, 2, 3, 12],
  };
}
function Difference({ issue }: { issue: GatewayIssue }) {
  return (
    <li className="grid gap-1 py-2">
      <p>{explain(issue)}</p>
      <span className="text-xs text-muted-foreground select-all">{issue.reference}</span>
      {issue.wanted != null && (
        <span className="tabular-nums">
          {m.fee_check_expected()} {formatRupiah(issue.wanted)}
        </span>
      )}
      {issue.observed != null && (
        <span className="tabular-nums">
          {m.fee_check_recorded()} {formatRupiah(issue.observed)}
        </span>
      )}
    </li>
  );
}

function Proof({ r }: { r: GatewayReconciliation }) {
  return (
    <div className="min-w-0">
      {r.status !== "matched" && <h3 className="mb-2 font-medium">{m.fee_check_verified()}</h3>}
      <Facts
        className="rounded-xl bg-subtle px-3"
        items={[
          { label: m.fee_check_settled(), value: formatRupiah(r.gross) },
          { label: m.fee_online_cost(), value: formatRupiah(-r.cost) },
          { label: m.fee_online_withheld(), value: formatRupiah(-r.withheld) },
          { label: m.fee_online_net(), value: formatRupiah(r.bank), strong: true },
        ]}
      />
      <details>
        <summary className="cursor-pointer py-3">{m.fee_check_applied()}</summary>
        <Facts
          items={[
            { label: m.fee_online_amount(), value: formatRupiah(r.captured) },
            { label: m.fee_online_applied(), value: formatRupiah(r.applied) },
            { label: m.fee_online_refund_amount(), value: formatRupiah(r.refunded) },
            { label: m.fee_online_held(), value: formatRupiah(heldAfterReturns(r)) },
          ]}
        />
      </details>
    </div>
  );
}

type CheckProps = { r: GatewayReconciliation; retry?: (day: string) => void; importBank: boolean };
function DayCheck({ r, retry, importBank }: CheckProps) {
  const state = states[r.status];
  const needBank = r.issues.some((i) => i.kind === "bank" && i.observed == null);
  return (
    <li className="grid min-w-0 gap-3 p-4 text-sm wrap-anywhere @2xl:gap-8 @2xl:has-[details]:grid-cols-2">
      <div className="flex min-w-0 flex-col items-start gap-2">
        <div className="flex flex-wrap items-center gap-2">
          <strong className="text-lg">{m.fee_check_to({ day: shortPlainDay(r.throughOn) })}</strong>
          <Badge tone={state.tone}>{state.label()}</Badge>
        </div>
        <span className="text-xs text-muted-foreground">
          {source(r)}, {momentText(r.checkedAt)}
        </span>
        {r.status === "incomplete" && <p>{m.fee_check_missing_help()}</p>}
        {r.issueCount > 0 && (
          <ul className="w-full divide-y">
            {r.issues.map((issue) => (
              <Difference
                key={[issue.kind, issue.reference, issue.wanted, issue.observed].join(":")}
                issue={issue}
              />
            ))}
          </ul>
        )}
        {r.issueCount > r.issues.length && <p>{m.fee_check_more({ count: r.issueCount })}</p>}
        {needBank && importBank && (
          <Button asChild variant="secondary">
            <Link to="/billing/bank-statements" search={true}>
              {m.fee_online_open_bank()}
            </Link>
          </Button>
        )}
        {retry && r.status !== "matched" && (
          <Button variant="secondary" onClick={() => retry(r.throughOn)}>
            <ArrowClockwiseIcon aria-hidden />
            {m.fee_check_again()}
          </Button>
        )}
      </div>
      {(r.status === "matched" || r.gross > 0) && <Proof r={r} />}
    </li>
  );
}

export function GatewayChecksPanel({
  unit,
  check,
  importBank,
  history,
  onHistory,
}: {
  unit: string;
  check: boolean;
  importBank: boolean;
  history: boolean;
  onHistory: (v: boolean) => void;
}) {
  const list = useListView<"daily" | "history">(history ? "history" : "daily");
  const [chosen, choose] = useState<string>();
  const query = useQuery({
    queryKey: ["fees", unit, "gatewayChecks", history, list.cursor],
    queryFn: () => gatewayChecks(unit, history, list.cursor),
    gcTime: 0,
  });
  const next = query.data?.nextCursor;
  return (
    <>
      <Card className="@container">
        <div className="border-b">
          <Toolbar<"daily" | "history">
            inset
            status={{
              label: m.fee_check_view(),
              value: list.view,
              onChange: (v) => {
                list.show(v);
                onHistory(v === "history");
              },
              options: [
                { value: "daily", label: m.fee_check_latest() },
                { value: "history", label: m.fee_check_history() },
              ],
            }}
          />
        </div>
        <ListState query={query} explain={errorMessage}>
          {(page) =>
            page.items.length === 0 ? (
              <EmptyState title={m.fee_check_empty()} />
            ) : (
              <ul className="divide-y">
                {page.items.map((r) => (
                  <DayCheck
                    key={r.id}
                    r={r}
                    retry={!history && check ? choose : undefined}
                    importBank={!history && importBank}
                  />
                ))}
              </ul>
            )
          }
        </ListState>
        <Pager previous={list.previous} next={next ? () => list.next(next) : undefined} />
      </Card>
      {chosen && (
        <ReportForm
          unit={unit}
          initialDay={chosen}
          onClose={() => {
            choose(undefined);
            list.restart();
          }}
        />
      )}
    </>
  );
}
