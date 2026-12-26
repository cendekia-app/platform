import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader, CardTitle } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Table, type Column } from "@cendekia/ui/components/table";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { useMemo, useState, type ReactNode } from "react";

type Filter<T> = { label: string; test: (row: T) => boolean };

/**
 * A list as a card: title, search, optional filter tabs, then the shared table. The page owns how
 * a row looks; this owns finding rows and the no-result state.
 */
export function ListCard<T>({
  icon,
  title,
  rows,
  text,
  columns,
  row,
  filters,
  actions,
  placeholder = "Cari",
  minWidth,
  footer,
}: {
  icon?: ReactNode;
  title: string;
  rows: T[];
  text: (row: T) => string;
  columns: Column[];
  row: (row: T, index: number) => ReactNode;
  filters?: Filter<T>[];
  actions?: ReactNode;
  placeholder?: string;
  minWidth?: string;
  footer?: ReactNode;
}) {
  const [q, setQ] = useState("");
  const [tab, setTab] = useState("0");

  const filterOptions = useMemo(() => {
    if (!filters) return undefined;
    return filters.map((f, i) => ({
      value: String(i),
      label: f.label,
      count: rows.reduce((acc, r) => (f.test(r) ? acc + 1 : acc), 0),
    }));
  }, [filters, rows]);

  const shown = useMemo(() => {
    const f = filters?.[Number(tab)];
    const needle = q.trim().toLowerCase();
    return rows.filter(
      (r) => (!f || f.test(r)) && (!needle || text(r).toLowerCase().includes(needle)),
    );
  }, [rows, filters, tab, q, text]);

  const toolbarFilters = useMemo(
    () =>
      filterOptions ? (
        <Segmented label={title} value={tab} onChange={setTab} options={filterOptions} />
      ) : undefined,
    [filterOptions, title, tab],
  );
  const emptyAction = useMemo(
    () => (q ? <Button onClick={() => setQ("")}>Hapus pencarian</Button> : undefined),
    [q],
  );

  return (
    <Card>
      <CardHeader className="flex-row items-center gap-3 space-y-0">
        {icon && (
          <span
            aria-hidden
            className="grid size-9 shrink-0 place-items-center rounded-lg bg-card text-foreground shadow-raised [&_svg]:size-5"
          >
            {icon}
          </span>
        )}
        <CardTitle className="min-w-0 flex-1 text-base">
          {title}{" "}
          <span className="ml-1 text-sm font-normal text-faint-foreground tabular">
            {shown.length}
          </span>
        </CardTitle>
        {actions && <div className="flex shrink-0 flex-wrap items-center gap-2">{actions}</div>}
      </CardHeader>
      <Toolbar
        inset
        search={q}
        onSearch={setQ}
        placeholder={placeholder}
        filters={toolbarFilters}
      />
      {shown.length > 0 ? (
        <Table columns={columns} caption={title} minWidth={minWidth}>
          {shown.map(row)}
        </Table>
      ) : (
        <EmptyState
          title="Tidak ada yang cocok"
          description={q ? `Tidak ada hasil untuk “${q}”.` : "Belum ada data di tab ini."}
          action={emptyAction}
        />
      )}
      {footer}
    </Card>
  );
}
