import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Table, type Column } from "@cendekia/ui/components/table";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { useMemo, useState, type ReactNode } from "react";

export type ListFilter<T> = { label: string; test: (row: T) => boolean };

/**
 * A list as a card: title, search, optional filter tabs, then the shared table. The page owns how a row looks; this
 * owns finding rows and the no-result state, which keeps the query and offers the way back.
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
  icon?: ReactNode | false;
  title: string;
  rows: T[];
  text: (row: T) => string;
  columns: Column[];
  row: (row: T, index: number) => ReactNode;
  filters?: ListFilter<T>[];
  actions?: ReactNode;
  placeholder?: string;
  minWidth?: string;
  footer?: ReactNode;
}) {
  const [query, setQuery] = useState("");
  const [tab, setTab] = useState("0");

  const shown = useMemo(() => {
    const activeFilter = filters?.[Number(tab)];
    const needle = query.trim().toLowerCase();
    return rows.filter(
      (item) =>
        (!activeFilter || activeFilter.test(item)) && text(item).toLowerCase().includes(needle),
    );
  }, [rows, filters, tab, query, text]);

  const emptyAction = useMemo(
    () => (query ? <Button onClick={() => setQuery("")}>Hapus pencarian</Button> : undefined),
    [query],
  );

  return (
    <Card>
      <CardHeader
        icon={icon}
        title={
          <>
            {title}{" "}
            <span className="ml-1 text-sm font-normal text-faint-foreground tabular">
              {shown.length}
            </span>
          </>
        }
        actions={actions}
      />
      <Toolbar
        inset
        search={query}
        onSearch={setQuery}
        placeholder={placeholder}
        status={
          filters
            ? {
                value: tab,
                onChange: setTab,
                label: `Filter ${title}`,
                options: filters.map((f, index) => ({
                  value: String(index),
                  label: f.label,
                  count: rows.filter(f.test).length,
                })),
              }
            : undefined
        }
      />
      {shown.length > 0 ? (
        <Table columns={columns} caption={title} minWidth={minWidth}>
          {shown.map(row)}
        </Table>
      ) : (
        <EmptyState
          title="Tidak ada yang cocok"
          description={query ? `Tidak ada hasil untuk “${query}”.` : "Belum ada data di tab ini."}
          action={emptyAction}
        />
      )}
      {footer}
    </Card>
  );
}
