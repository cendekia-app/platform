import { m } from "@cendekia/i18n/messages";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Segmented } from "@cendekia/ui/components/segmented";
import { useCallback, useMemo, useState } from "react";

import { ExportMenu } from "~/components/data-transfer/export-menu";
import type { ExportTable } from "~/lib/spreadsheet";

import { demoLedger } from "../hooks/demo-ledger";
import {
  LEDGER_KINDS,
  summarizeToday,
  type LedgerEntry,
  type LedgerKind,
  type LedgerRepository,
} from "../model/ledger-repository";
import { LedgerEntrySheet } from "./ledger-entry-sheet";
import { formatSignedRupiah, ledgerKindLabel } from "./ledger-kind-badge";
import { LedgerKpiStrip } from "./ledger-kpi-strip";
import { LedgerTable } from "./ledger-table";

export function LedgerPage({ canAct, unitLabel }: { canAct: boolean; unitLabel?: string }) {
  const [repository] = useState(() =>
    import.meta.env.VITE_API_MOCK === "true" ? demoLedger() : null,
  );
  return repository ? (
    <LedgerBoard repository={repository} canAct={canAct} unitLabel={unitLabel} />
  ) : (
    <Page>
      <PageHeader title={m.nav_ledger()} />
      <Block>
        <Card pad>
          <p className="text-sm text-muted-foreground">{m.ledger_live()}</p>
        </Card>
      </Block>
    </Page>
  );
}

export function LedgerBoard({
  repository,
  canAct,
  unitLabel,
}: {
  repository: LedgerRepository;
  canAct: boolean;
  unitLabel?: string;
}) {
  const [rows, setRows] = useState<LedgerEntry[]>(() => repository.list());
  const [kind, setKind] = useState<"all" | LedgerKind>("all");
  const [selectedId, setSelectedId] = useState<string | null>(null);

  const visibleRows = rows.filter((entry) => kind === "all" || entry.kind === kind);
  const summary = summarizeToday(rows);
  const selected = rows.find((entry) => entry.id === selectedId) ?? null;

  const visibleKinds = LEDGER_KINDS.filter(
    (k) => k !== "reversal" || rows.some((entry) => entry.kind === "reversal"),
  );

  const buildExportTable = useCallback(
    (filtered: boolean): ExportTable => {
      const source = filtered ? visibleRows : rows;
      return {
        header: [
          m.ledger_col_time(),
          m.ledger_col_description(),
          m.ledger_col_kind(),
          m.ledger_col_recorded_by(),
          m.ledger_col_amount(),
        ],
        rows: source.map((entry) => [
          `${entry.day} ${entry.at}`,
          `${entry.title} — ${entry.detail}`,
          ledgerKindLabel(entry.kind),
          entry.by,
          formatSignedRupiah(entry.amount),
        ]),
      };
    },
    [visibleRows, rows],
  );

  const exportAction = useMemo(
    () => (
      <ExportMenu
        subject={m.ledger_export_subject()}
        kind="data"
        filtered
        table={buildExportTable}
      />
    ),
    [buildExportTable],
  );

  const handleReverse = (entryId: string, reason: string) => {
    const updated = repository.reverse(entryId, reason, "Sri Rahayu");
    setRows(updated);
  };

  const meta = unitLabel ? [unitLabel, repository.period] : [repository.period];

  return (
    <Page className="wrap-anywhere">
      <PageHeader title={m.nav_ledger()} meta={meta} actions={exportAction} />
      <Block>
        <LedgerKpiStrip
          summary={summary}
          dailyFlow={repository.dailyFlow}
          bankDeposit={repository.bankDeposit}
        />
      </Block>
      <Block>
        <Card>
          <CardHeader title={m.ledger_filter_label()} />
          <div className="flex flex-wrap items-center gap-2 p-3">
            <Segmented
              size="sm"
              label={m.ledger_filter_label()}
              className="max-w-full overflow-x-auto pointer-coarse:[&_button]:h-11"
              value={kind}
              onChange={setKind}
              options={[
                { value: "all", label: m.ledger_filter_all(), count: rows.length },
                ...visibleKinds.map((k) => ({
                  value: k,
                  label: ledgerKindLabel(k),
                  count: rows.filter((entry) => entry.kind === k).length,
                })),
              ]}
            />
          </div>
          <LedgerTable
            rows={visibleRows}
            allRows={rows}
            onSelect={(entry) => setSelectedId(entry.id)}
          />
        </Card>
      </Block>
      <LedgerEntrySheet
        entry={selected}
        allRows={rows}
        canAct={canAct}
        onClose={() => setSelectedId(null)}
        onReverse={handleReverse}
      />
    </Page>
  );
}
