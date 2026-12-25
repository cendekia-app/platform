import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Avatar } from "@cendekia/ui/components/avatar";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Cell, Table } from "@cendekia/ui/components/table";
import { cn } from "@cendekia/ui/lib/utils";
import { MoonIcon, ScaleIcon } from "@heroicons/react/24/outline";
import { CheckCircleIcon, ExclamationTriangleIcon } from "@heroicons/react/24/solid";
import { useMemo } from "react";

import { Money } from "~/components/dashboard/money";
import { ExportMenu } from "~/components/data-transfer/export-menu";

import { useReconciliation } from "../hooks/use-reports";
import {
  buildReconciliationExportTable,
  computeReconciliationTotals,
} from "../model/reports-model";
import type { DormantAccountRow, ReconciliationSnapshot } from "../model/reports-repository";
import { ReportsState } from "./reports-state";

export interface ReconciliationPageProps {
  canExport?: boolean;
}

export function ReconciliationPage({ canExport = false }: ReconciliationPageProps = {}) {
  const { query } = useReconciliation();
  if (!query.data) {
    return (
      <ReportsState
        title={m.nav_reconciliation()}
        unavailableTitle={m.reconciliation_unavailable()}
        unavailableDescription={m.reconciliation_unavailable_hint()}
        query={query}
      />
    );
  }
  return <ReconciliationView snapshot={query.data} canExport={canExport} />;
}

function ReconciliationView({
  snapshot,
  canExport,
}: {
  snapshot: ReconciliationSnapshot;
  canExport: boolean;
}) {
  const totals = computeReconciliationTotals(snapshot);
  const exportAction = useMemo(
    () =>
      canExport ? (
        <ExportMenu
          subject={m.reconciliation_subject()}
          label={m.reports_download_action()}
          kind="data"
          table={() => buildReconciliationExportTable(snapshot)}
        />
      ) : undefined,
    [canExport, snapshot],
  );

  return (
    <Page>
      <PageHeader
        title={m.nav_reconciliation()}
        meta={[
          m.reconciliation_as_of({ date: snapshot.asOf }),
          m.reconciliation_locked_by({ name: snapshot.lockedBy, time: snapshot.lockedAt }),
        ]}
        actions={exportAction}
      />

      <Block>
        <output
          className={cn(
            "flex items-center gap-3 rounded-xl px-5 py-4",
            totals.balanced
              ? "bg-success-soft text-success-ink"
              : "bg-destructive-soft text-destructive-ink",
          )}
        >
          {totals.balanced ? (
            <CheckCircleIcon className="size-6 shrink-0" aria-hidden />
          ) : (
            <ExclamationTriangleIcon className="size-6 shrink-0" aria-hidden />
          )}
          <div className="min-w-0 wrap-anywhere">
            <div className="text-lg font-semibold">
              {totals.balanced
                ? m.reconciliation_balanced()
                : m.reconciliation_mismatch({ amount: formatRupiah(Math.abs(totals.difference)) })}
            </div>
            <div className="text-sm opacity-80">
              {m.reconciliation_basis({ date: snapshot.asOf })}
            </div>
          </div>
        </output>
      </Block>

      <Block className="grid gap-3 @3xl:grid-cols-2">
        <BalanceSideCard
          title={m.reconciliation_owed_title()}
          rows={[
            [m.reconciliation_owed_savings(), snapshot.savings],
            [m.reconciliation_owed_payables(), snapshot.payables],
            [m.reconciliation_owed_suspense(), snapshot.suspense],
          ]}
          total={[m.reconciliation_owed_total(), totals.owed]}
        />
        <BalanceSideCard
          title={m.reconciliation_held_title()}
          rows={[
            [m.reconciliation_held_safe(), snapshot.safeCounted],
            [m.reconciliation_held_bank(), snapshot.bank],
            [m.reconciliation_held_staff_cash(), snapshot.staffCash],
            [m.reconciliation_held_staff_receivables(), snapshot.staffReceivables],
          ]}
          total={[m.reconciliation_held_total(), totals.held]}
        />
      </Block>

      <Block>
        <DormantAccountsCard accounts={snapshot.dormantAccounts} />
      </Block>
    </Page>
  );
}

function BalanceSideCard({
  title,
  rows,
  total,
}: {
  title: string;
  rows: readonly [string, number][];
  total: [string, number];
}) {
  return (
    <Card>
      <CardHeader {...{ icon: <ScaleIcon /> }} title={title} />
      <div className="px-5 pt-2 pb-5">
        <dl className="flex flex-col text-sm">
          {rows.map(([label, amount]) => (
            <div key={label} className="flex flex-wrap justify-between gap-4 border-b py-2.5">
              <dt className="text-muted-foreground">{label}</dt>
              <dd className="font-medium tabular">
                <Money value={amount} />
              </dd>
            </div>
          ))}
          <div className="flex flex-wrap items-baseline justify-between gap-4 pt-3">
            <dt className="font-semibold">{total[0]}</dt>
            <dd className="text-lg font-semibold tabular">
              <Money value={total[1]} size="lg" />
            </dd>
          </div>
        </dl>
      </div>
    </Card>
  );
}

function DormantAccountsCard({ accounts }: { accounts: readonly DormantAccountRow[] }) {
  return (
    <Card>
      <CardHeader
        {...{ icon: <MoonIcon /> }}
        title={m.reconciliation_dormant_title()}
        description={m.reconciliation_dormant_desc()}
      />
      <div className="min-w-0">
        <Table
          caption={m.reconciliation_dormant_title()}
          columns={[
            { label: m.reconciliation_col_student() },
            { label: m.reconciliation_col_class() },
            { label: m.reconciliation_col_last() },
            { label: m.reconciliation_col_balance(), align: "right" },
          ]}
        >
          {accounts.map((row) => (
            <tr key={row.id}>
              <Cell strong>
                <span className="inline-flex items-center gap-2">
                  <Avatar name={row.studentName} size="xs" aria-hidden />
                  {row.studentName}
                </span>
              </Cell>
              <Cell muted>{row.classCode}</Cell>
              <Cell muted>{row.lastActivity}</Cell>
              <Cell align="right">
                <Money value={row.balance} />
              </Cell>
            </tr>
          ))}
        </Table>
      </div>
    </Card>
  );
}
