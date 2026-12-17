import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { useCallback, useMemo, useRef, useState } from "react";

import { DataGrid, GridViewMenu, useGrid, type GridColumn } from "~/components/data-grid/data-grid";
import type { FilterField, FilterRule } from "~/components/data-grid/data-grid-model";
import { FilterBuilder } from "~/components/data-grid/filter-builder";
import { ExportMenu } from "~/components/data-transfer/export-menu";

import type { SavingsAccountOption } from "../model/savings-repository";

/** The active unit's savings accounts as a work list: search, a class filter, columns and export. */
export function AccountsCard({
  accounts,
  unavailable,
  loading,
  error,
  exportAvailable,
  onRetry,
}: {
  accounts: SavingsAccountOption[];
  /** The data source cannot list accounts yet: say so rather than show an empty unit. */
  unavailable: boolean;
  loading: boolean;
  error: boolean;
  /** Export only a successful list, not cached rows during a refresh or after a failure. */
  exportAvailable: boolean;
  onRetry: () => void;
}) {
  const heading = useRef<HTMLHeadingElement>(null);
  const columns = useMemo(() => accountColumns(), []);
  const [search, setSearch] = useState("");
  const [rules, setRules] = useState<FilterRule[]>([]);
  const fields = useMemo<FilterField[]>(() => {
    const classes = [...new Set(accounts.map((a) => a.classGroup))].toSorted();
    return [
      {
        id: "class",
        label: m.savings_accounts_class(),
        kind: "option",
        options: classes.map((c) => ({ value: c, label: c })),
      },
    ];
  }, [accounts]);
  const grid = useGrid({
    rows: accounts,
    columns,
    storageKey: "savings-accounts",
    search,
    searchIn: ["student", "nis"],
    rules,
    fields,
    initialSort: { id: "student", dir: "asc" },
  });
  const noMatch = !loading && !error && !unavailable && grid.total > 0 && grid.view.length === 0;
  const clearFilters = useCallback(() => {
    setSearch("");
    setRules([]);
  }, []);
  const table = (shown: boolean) => ({
    header: grid.columns.map((c) => c.label),
    rows: (shown ? grid.view : accounts).map((a) =>
      grid.columns.map((c) => String(c.value(a) ?? "")),
    ),
  });
  const filter = useMemo(
    () => <FilterBuilder fields={fields} rules={rules} onChange={setRules} />,
    [fields, rules],
  );
  const empty = useMemo(
    () => (
      <EmptyState
        title={unavailable ? m.savings_accounts_unavailable() : m.savings_accounts_empty()}
        description={
          unavailable ? m.savings_accounts_unavailable_hint() : m.savings_accounts_empty_hint()
        }
      />
    ),
    [unavailable],
  );
  return (
    <Card>
      <CardHeader>
        <h2
          ref={heading}
          tabIndex={-1}
          className="w-fit rounded-sm text-lg font-semibold focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring"
        >
          {m.savings_accounts_title()}
        </h2>
      </CardHeader>
      <Toolbar
        inset
        search={search}
        onSearch={setSearch}
        placeholder={m.savings_accounts_search()}
        filters={filter}
        actions={
          <>
            <GridViewMenu grid={grid} />
            {exportAvailable && grid.view.length > 0 && (
              <ExportMenu
                subject={m.savings_accounts_subject()}
                filtered={grid.filtered}
                table={table}
              />
            )}
          </>
        }
      />
      {noMatch ? (
        <NoMatchingAccounts clearFilters={clearFilters} />
      ) : (
        <DataGrid
          grid={grid}
          caption={m.savings_accounts_title()}
          rowKey={(a) => a.id}
          loading={loading}
          error={error}
          onRetry={() => {
            // Keep a local focus target before the retry control disappears with the error state.
            heading.current?.focus();
            onRetry();
          }}
          empty={empty}
          onClearFilters={clearFilters}
        />
      )}
    </Card>
  );
}

function NoMatchingAccounts({ clearFilters }: { clearFilters: () => void }) {
  const clearLabel = m.kit_grid_clear_filters();
  const clearAction = useMemo(
    () => (
      <Button className="pointer-coarse:min-h-11" onClick={clearFilters}>
        {clearLabel}
      </Button>
    ),
    [clearFilters, clearLabel],
  );
  return (
    <EmptyState
      title={m.kit_grid_no_match()}
      description={m.kit_grid_no_match_hint()}
      action={clearAction}
    />
  );
}

/** Built per render tree, so each label follows the locale in force. */
function accountColumns(): GridColumn<SavingsAccountOption>[] {
  return [
    {
      id: "student",
      label: m.savings_accounts_student(),
      value: (a) => a.studentName,
      main: true,
      sortable: true,
    },
    {
      id: "nis",
      label: m.savings_accounts_nis(),
      value: (a) => a.nis,
      width: "w-28",
      sortable: true,
    },
    {
      id: "class",
      label: m.savings_accounts_class(),
      value: (a) => a.classGroup,
      width: "w-28",
      sortable: true,
    },
  ];
}
