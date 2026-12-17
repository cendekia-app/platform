import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { BulkBar } from "@cendekia/ui/components/bulk-bar";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { Checkbox } from "@cendekia/ui/components/checkbox";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Cell, Table } from "@cendekia/ui/components/table";
import { Tag } from "@cendekia/ui/components/tag";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { PrinterIcon } from "@heroicons/react/20/solid";
import { useMemo, useState } from "react";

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
import { AccountAvatar } from "./account-avatar";
import { AccountImport } from "./account-import";
import { AccountSheet } from "./account-sheet";
import { AccountStatusBadge, accountStatusLabel } from "./account-status-badge";
import { AccountsLiveLookup } from "./accounts-live-lookup";
import { AccountsOverview } from "./accounts-overview";

export function AccountsPage({
  unitId,
  lens = "kelola",
  canAct,
}: {
  unitId?: string;
  lens?: "kelola" | "pantau";
  canAct: boolean;
}) {
  const [repository] = useState<SavingsAccountsRepository>(() =>
    import.meta.env.VITE_API_MOCK === "true" ? demoSavingsAccounts() : liveSavingsAccountsApi,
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

  const exportControl = useMemo(() => {
    return (
      <>
        {canAct && <AccountImport />}
        <AccountsExport rows={rows} shown={shown} />
      </>
    );
  }, [rows, shown, canAct]);
  const clear = useMemo(
    () =>
      query ? (
        <Button size="sm" onClick={() => setQuery("")}>
          {m.savings_accounts_clear_search()}
        </Button>
      ) : undefined,
    [query],
  );
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={m.nav_accounts()}
        meta={[m.savings_accounts_updated({ time: repository.updatedAt })]}
        actions={exportControl}
      />
      <Block>
        <Card className="flex flex-col overflow-hidden @max-xl:[&_tr>:nth-child(3)]:hidden @max-2xl:[&_tr>:nth-child(4)]:hidden @max-xl:[&_tr>:nth-child(5)]:hidden @max-xl:[&_tr>:nth-child(7)]:hidden @max-xl:[&_tr>td]:px-2 @max-xl:[&_tr>th]:px-2">
          <AccountToolbar
            rows={rows}
            query={query}
            setQuery={setQuery}
            status={status}
            setStatus={setStatus}
            setSelected={setSelected}
          />
          {shown.length === 0 ? (
            <div className="p-6">
              <EmptyState
                title={m.savings_accounts_empty_title()}
                description={query ? m.savings_accounts_empty_search({ query }) : undefined}
                action={clear}
              />
            </div>
          ) : (
            <AccountTable
              shown={shown}
              selected={selected}
              setSelected={setSelected}
              setOpenNis={setOpenNis}
            />
          )}
          <div className="border-t px-4 py-2.5 text-xs text-muted-foreground">
            {m.savings_accounts_showing({ shown: shown.length, total: rows.length })}
          </div>
        </Card>
      </Block>
      <BulkBar
        count={selected.size}
        noun={m.savings_accounts_bulk_noun()}
        onClear={() => setSelected(new Set())}
        actions={
          <>
            <Button size="sm" variant="ghost" onClick={() => window.print()}>
              <PrinterIcon />
              {m.savings_accounts_print_passbook()}
            </Button>
            <AccountsExport rows={rows.filter((row) => selected.has(row.nis))} />
          </>
        }
      />
      <AccountSheet
        account={openAccount}
        history={openAccount ? repository.getHistory(openAccount) : []}
        canAct={canAct}
        onClose={() => setOpenNis(null)}
        onStatusChange={(nis, nextStatus, reason) =>
          setRows(repository.setStatus(nis, nextStatus, reason))
        }
      />
    </Page>
  );
}

type SelectionSetter = React.Dispatch<React.SetStateAction<Set<string>>>;
function AccountTable({
  shown,
  selected,
  setSelected,
  setOpenNis,
}: {
  shown: AccountRecord[];
  selected: Set<string>;
  setSelected: SelectionSetter;
  setOpenNis: (nis: string) => void;
}) {
  const toggleAll = (checked: boolean) => {
    setSelected(checked ? new Set(shown.map((a) => a.nis)) : new Set());
  };
  const toggleOne = (nis: string, checked: boolean) => {
    setSelected((prev) => {
      const next = new Set(prev);
      if (checked) next.add(nis);
      else next.delete(nis);
      return next;
    });
  };

  return (
    <Table
      minWidth="min-w-0 table-fixed"
      caption={m.nav_accounts()}
      columns={[
        {
          key: "select",
          label: (
            <Checkbox
              aria-label={m.savings_accounts_select_all()}
              checked={shown.length > 0 && shown.every((a) => selected.has(a.nis))}
              onCheckedChange={(v) => toggleAll(v === true)}
            />
          ),
          className: "w-10",
        },
        { label: m.savings_accounts_col_student() },
        { label: m.savings_accounts_col_class(), className: "w-16" },
        { label: m.savings_accounts_col_spent(), align: "right", className: "w-28" },
        { label: m.savings_accounts_col_last(), className: "w-24" },
        { label: m.savings_accounts_col_balance(), align: "right", className: "w-28" },
        { label: m.savings_accounts_col_status(), className: "w-24" },
      ]}
    >
      {shown.map((a) => (
        <tr key={a.nis}>
          <Cell>
            <Checkbox
              aria-label={m.savings_accounts_select_row({ name: a.name })}
              checked={selected.has(a.nis)}
              onCheckedChange={(v) => toggleOne(a.nis, v === true)}
            />
          </Cell>
          <Cell strong>
            <button
              type="button"
              onClick={() => setOpenNis(a.nis)}
              aria-label={m.savings_accounts_open_row({ name: a.name })}
              className="flex w-full min-w-0 items-center gap-2.5 rounded-md text-left focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none pointer-coarse:min-h-11"
            >
              <AccountAvatar account={a} />
              <span className="min-w-0">
                <span className="block truncate">{a.name}</span>
                <Tag className="mt-0.5">{a.nis}</Tag>
              </span>
            </button>
          </Cell>
          <Cell>{a.classCode}</Cell>
          <Cell align="right" muted>
            {a.spent ? formatRupiah(a.spent) : "—"}
          </Cell>
          <Cell muted>{a.last}</Cell>
          <Cell align="right" strong warn={isLowBalance(a)}>
            {formatRupiah(a.balance)}
          </Cell>
          <Cell>
            <AccountStatusBadge status={a.status} />
          </Cell>
        </tr>
      ))}
    </Table>
  );
}
function AccountToolbar({
  rows,
  query,
  setQuery,
  status,
  setStatus,
  setSelected,
}: {
  rows: AccountRecord[];
  query: string;
  setQuery: (query: string) => void;
  status: AccountFilterStatus;
  setStatus: (status: AccountFilterStatus) => void;
  setSelected: SelectionSetter;
}) {
  const filters = useMemo(
    () => (
      <Segmented
        size="sm"
        label={m.savings_accounts_status_label()}
        className="max-w-full overflow-x-auto @max-sm:[&_button]:px-2 pointer-coarse:[&_button]:h-11"
        value={status}
        onChange={(next) => {
          setStatus(next);
          setSelected(new Set());
        }}
        options={[
          {
            value: "active",
            label: m.savings_accounts_status_active(),
            count: rows.filter((a) => a.status === "active").length,
          },
          {
            value: "low",
            label: m.savings_accounts_status_low(),
            count: rows.filter((a) => isLowBalance(a)).length,
          },
          {
            value: "frozen",
            label: m.savings_accounts_status_frozen(),
            count: rows.filter((a) => a.status === "frozen").length,
          },
          {
            value: "closed",
            label: m.savings_accounts_status_closed(),
            count: rows.filter((a) => a.status === "closed").length,
          },
        ]}
      />
    ),
    [rows, status, setStatus, setSelected],
  );
  return (
    <Toolbar
      inset
      search={query}
      onSearch={setQuery}
      placeholder={m.savings_accounts_search_by_class()}
      className="@3xl:[&>div>div]:w-full @3xl:[&>div>div>div:last-child]:order-first @3xl:[&>div>div>div:last-child]:mr-auto"
      filters={filters}
    />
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
        a.last,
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
