import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Avatar } from "@cendekia/ui/components/avatar";
import { BulkBar } from "@cendekia/ui/components/bulk-bar";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Tag } from "@cendekia/ui/components/tag";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { PrinterIcon } from "@heroicons/react/20/solid";
import { useMemo, useState } from "react";

import { DataList, type DataColumn } from "~/components/common/data-list";
import { Pagination } from "~/components/data-grid/pagination";
import { ExportMenu } from "~/components/data-transfer/export-menu";
import { Block, Page, PageHeader } from "~/components/page/page";
import type { ExportTable } from "~/lib/spreadsheet";

import { demoSavingsAccounts } from "../hooks/demo-savings-accounts";
import { liveSavingsAccountsApi } from "../hooks/savings-accounts-api";
import {
  filterAccounts,
  isLowBalance,
  type AccountFilterStatus,
  type AccountRecord,
  type SavingsAccountsRepository,
} from "../model/savings-accounts-repository";
import { AccountImport } from "./account-import";
import { AccountSheet } from "./account-sheet";
import { AccountStatusBadge, accountStatusLabel } from "./account-status-badge";
import { AccountsLiveLookup } from "./accounts-live-lookup";
import { AccountsOverview } from "./accounts-overview";
import { accountDate, printPassbooks } from "./passbook";
export function AccountsPage({
  rights,
  role,
  actor,
  unitId,
  lens = "kelola",
  canAct,
}: {
  rights?: SavingsAccountsRepository["rights"];
  role?: SavingsAccountsRepository["role"];
  actor?: string;
  unitId?: string;
  lens?: "kelola" | "pantau";
  canAct: boolean;
}) {
  const [repository] = useState<SavingsAccountsRepository>(() =>
    import.meta.env.VITE_API_MOCK === "true"
      ? demoSavingsAccounts(role, actor)
      : { ...liveSavingsAccountsApi, rights },
  );
  return <AccountsScreen repository={repository} unitId={unitId} lens={lens} canAct={canAct} />;
}

export function AccountsScreen({
  repository,
  unitId,
  lens = "kelola",
  canAct,
}: {
  repository: SavingsAccountsRepository;
  unitId?: string;
  lens?: "kelola" | "pantau";
  canAct: boolean;
}) {
  const initialRows = repository.list();
  if (repository.mode === "live" || initialRows === null) {
    return <AccountsLiveLookup repository={repository} unitId={unitId} />;
  }
  if (lens === "pantau") {
    return <AccountsOverview rows={initialRows} updatedAt={repository.updatedAt} />;
  }
  return <AccountsList repository={repository} initialRows={initialRows} canAct={canAct} />;
}

function AccountsList({
  repository,
  initialRows,
  canAct,
}: {
  repository: SavingsAccountsRepository;
  initialRows: AccountRecord[];
  canAct: boolean;
}) {
  const [rows, setRows] = useState<AccountRecord[]>(initialRows);
  const [query, setQuery] = useState("");
  const [status, setStatus] = useState<AccountFilterStatus>("active");
  const [selected, setSelected] = useState<Set<string>>(() => new Set());
  const [openNis, setOpenNis] = useState<string | null>(null);

  const shown = useMemo(() => filterAccounts(rows, status, query), [rows, status, query]);
  const openAccount = rows.find((a) => a.nis === openNis) ?? null;

  const exportControl = useMemo(
    () => (
      <>
        {canAct && <AccountImport />}
        <AccountsExport rows={rows} shown={shown} />
      </>
    ),
    [rows, shown, canAct],
  );

  const bulkActions = useMemo(
    () => (
      <>
        <Button
          size="sm"
          variant="ghost"
          onClick={() =>
            printPassbooks(
              rows.filter((row) => selected.has(row.nis)),
              (account) => repository.getHistory(account),
            )
          }
        >
          <PrinterIcon />
          {m.savings_accounts_print_passbook()}
        </Button>
        <AccountsExport rows={rows.filter((row) => selected.has(row.nis))} />
      </>
    ),
    [rows, selected, repository],
  );

  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={m.nav_accounts()}
        meta={[m.savings_accounts_updated({ time: repository.updatedAt })]}
        actions={exportControl}
      />
      <Block>
        <AccountsListCard
          rows={rows}
          shown={shown}
          query={query}
          onQuery={setQuery}
          status={status}
          onStatus={(next) => {
            setStatus(next);
            setSelected(new Set());
          }}
          selected={selected}
          onSelect={setSelected}
          onOpen={setOpenNis}
        />
      </Block>
      <BulkBar
        count={selected.size}
        noun={m.savings_accounts_bulk_noun()}
        onClear={() => setSelected(new Set())}
        actions={bulkActions}
      />
      <AccountSheet
        account={openAccount}
        history={openAccount ? repository.getHistory(openAccount) : []}
        canAct={
          canAct &&
          (repository.role === "principal" ||
            (repository.role === "treasurer" && openAccount?.status === "active"))
        }
        onClose={() => setOpenNis(null)}
        onStatusChange={(nis, nextStatus, reason) =>
          setRows(repository.setStatus(nis, nextStatus, reason))
        }
      />
    </Page>
  );
}

function accountColumns(): DataColumn[] {
  return [
    { label: m.savings_accounts_col_student(), main: true },
    { label: m.savings_accounts_col_class(), width: "w-16" },
    { label: m.savings_accounts_col_spent(), width: "w-28", align: "right", hide: "@2xl" },
    { label: m.savings_accounts_col_last(), width: "w-24", hide: "@xl" },
    { label: m.savings_accounts_col_balance(), width: "w-28", align: "right", strong: true },
    { label: m.savings_accounts_col_status(), width: "w-24" },
  ];
}

function AccountsListCard({
  rows,
  shown,
  query,
  onQuery,
  status,
  onStatus,
  selected,
  onSelect,
  onOpen,
}: {
  rows: AccountRecord[];
  shown: AccountRecord[];
  query: string;
  onQuery: (q: string) => void;
  status: AccountFilterStatus;
  onStatus: (next: AccountFilterStatus) => void;
  selected: Set<string>;
  onSelect: (next: Set<string>) => void;
  onOpen: (nis: string) => void;
}) {
  const [page, setPage] = useState(1);
  const toolbarStatus = useMemo(
    () => ({
      label: m.savings_accounts_status_label(),
      value: status,
      onChange: (next: AccountFilterStatus) => {
        setPage(1);
        onStatus(next);
      },
      options: accountStatusOptions(rows),
    }),
    [rows, status, onStatus],
  );

  const clear = useMemo(
    () =>
      query ? (
        <Button size="sm" onClick={() => onQuery("")}>
          {m.savings_accounts_clear_search()}
        </Button>
      ) : undefined,
    [query, onQuery],
  );

  const empty = useMemo(
    () => (
      <EmptyState
        title={m.savings_accounts_empty_title()}
        description={query ? m.savings_accounts_empty_search({ query }) : undefined}
        action={clear}
      />
    ),
    [query, clear],
  );

  const columns = useMemo(() => accountColumns(), []);
  const pageSize = 5;
  const pages = Math.max(1, Math.ceil(shown.length / pageSize));
  const current = Math.min(page, pages);
  const visible = shown.slice((current - 1) * pageSize, current * pageSize);

  return (
    <Card>
      <Toolbar
        inset
        search={query}
        onSearch={(value) => {
          setPage(1);
          onQuery(value);
        }}
        placeholder={m.savings_accounts_search_by_class()}
        status={toolbarStatus}
      />
      <DataList
        columns={columns}
        selected={selected}
        onSelect={(next) => {
          // The header checkbox changes only the current page.
          const merged = new Set(selected);
          for (const row of visible) {
            if (next.has(row.nis)) merged.add(row.nis);
            else merged.delete(row.nis);
          }
          onSelect(merged);
        }}
        empty={empty}
        rows={visible.map((a) => ({
          key: a.nis,
          focusKey: `account-${a.nis}`,
          onClick: () => onOpen(a.nis),
          tone: isLowBalance(a) ? ("warning" as const) : undefined,
          cells: [
            <span key="student" className="contents">
              <Avatar aria-hidden="true" name={a.name} size="md" />
              <span className="min-w-0">
                <span className="block truncate">{a.name}</span>
                <Tag className="mt-0.5">{a.nis}</Tag>
              </span>
            </span>,
            a.classCode,
            a.spent ? formatRupiah(a.spent) : "—",
            accountDate(a.last),
            formatRupiah(a.balance),
            <AccountStatusBadge key="status" status={a.status} />,
          ],
        }))}
      />
      {pages > 1 ? (
        <Pagination
          page={current}
          pages={pages}
          onPage={setPage}
          shown={visible.length}
          total={shown.length}
          label={m.nav_accounts()}
        />
      ) : (
        <div className="border-t px-4 py-2.5 text-xs text-muted-foreground">
          {m.savings_accounts_showing({ shown: shown.length, total: rows.length })}
        </div>
      )}
    </Card>
  );
}

function AccountsExport({ rows, shown }: { rows: AccountRecord[]; shown?: AccountRecord[] }) {
  const buildExport = (filtered: boolean): ExportTable => {
    const source = filtered && shown ? shown : rows;
    return {
      header: [
        m.savings_accounts_col_student(),
        "NIS",
        m.savings_accounts_col_class(),
        m.savings_accounts_col_spent(),
        m.savings_accounts_col_last(),
        m.savings_accounts_col_balance(),
        m.savings_accounts_col_status(),
      ],
      rows: source.map((a) => [
        a.name,
        a.nis,
        a.classCode,
        a.spent ? formatRupiah(a.spent) : "—",
        accountDate(a.last),
        formatRupiah(a.balance),
        accountStatusLabel(a.status),
      ]),
    };
  };

  return (
    <ExportMenu
      subject={m.savings_accounts_export_subject()}
      kind="data"
      filtered={!!shown}
      table={buildExport}
    />
  );
}

function accountStatusOptions(rows: AccountRecord[]) {
  return [
    {
      value: "active" as const,
      label: m.savings_accounts_status_active(),
      count: rows.filter((a) => a.status === "active").length,
    },
    {
      value: "low" as const,
      label: m.savings_accounts_status_low(),
      count: rows.filter((a) => isLowBalance(a)).length,
    },
    {
      value: "frozen" as const,
      label: m.savings_accounts_status_frozen(),
      count: rows.filter((a) => a.status === "frozen").length,
    },
    {
      value: "closed" as const,
      label: m.savings_accounts_status_closed(),
      count: rows.filter((a) => a.status === "closed").length,
    },
  ];
}
