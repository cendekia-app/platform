import { m } from "@cendekia/i18n/messages";
import { Card } from "@cendekia/ui/components/card";
import { DataList, type DataColumn, type DataRow } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import type { SegmentedOption } from "@cendekia/ui/components/segmented";
import { Toolbar } from "@cendekia/ui/components/toolbar";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState, type ReactNode } from "react";

import { errorMessage } from "~/api/errors";
import { ListState, Pager } from "~/components/directory/directory-card";

export type Page<T> = { items: T[]; countPending?: boolean; nextCursor?: string };

/** Which part of a list is shown. A new view starts again from its first page. */
export function useListView<V extends string>(first: V) {
  const [view, setView] = useState(first);
  const [pages, setPages] = useState<string[]>([]);
  return {
    view,
    cursor: pages.at(-1),
    show: (to: V) => {
      setPages([]);
      setView(to);
    },
    restart: () => setPages([]),
    previous: pages.length ? () => setPages(pages.slice(0, -1)) : undefined,
    next: (cursor: string) => setPages([...pages, cursor]),
  };
}
type ListView<V extends string> = ReturnType<typeof useListView<V>>;

/** A page of fee records in one card: views and actions on top, rows, then the pager. */
export function FeeList<T, V extends string>({
  name,
  unit,
  list,
  load,
  filter = "",
  views,
  viewLabel,
  filters,
  actions,
  columns,
  row,
  empty,
}: {
  /** Names the records in the cache, so a change elsewhere can refresh them. */
  name: string;
  unit: string;
  list: ListView<V>;
  load: (view: V, cursor: string | undefined) => Promise<Page<T>>;
  /** Anything else that changes what `load` returns. */
  filter?: string;
  views: SegmentedOption<V>[];
  viewLabel: string;
  filters?: ReactNode;
  actions?: ReactNode;
  columns: DataColumn[];
  row: (item: T) => DataRow;
  empty: { title: string; description?: string; action?: ReactNode };
}) {
  const query = useQuery({
    queryKey: ["fees", unit, name, list.view, filter, list.cursor],
    queryFn: () => load(list.view, list.cursor),
    gcTime: 0,
  });
  const next = query.data?.nextCursor;
  const waiting = query.data?.countPending;
  const noRows = waiting ? <EmptyState title={m.fee_count_wait()} /> : <EmptyState {...empty} />;
  return (
    <Card>
      {(views.length > 1 || filters || actions) && (
        <Toolbar<V>
          inset
          status={
            views.length > 1
              ? { label: viewLabel, value: list.view, onChange: list.show, options: views }
              : undefined
          }
          filters={filters}
          actions={actions}
        />
      )}
      {waiting && !!query.data?.items.length && (
        <output className="border-b px-4 py-3 text-sm text-muted-foreground">
          {m.fee_count_pending()}
        </output>
      )}
      <ListState
        query={query}
        explain={errorMessage}
        empty={query.data?.items.length === 0 ? noRows : undefined}
      >
        {(page) => <DataList columns={columns} rows={page.items.map(row)} />}
      </ListState>
      <Pager previous={list.previous} next={next ? () => list.next(next) : undefined} />
    </Card>
  );
}

/** Reads every fee list of the unit again after a change; bills, receipts and cash move together. */
export function useRefresh(unit: string) {
  const cache = useQueryClient();
  return () => void cache.invalidateQueries({ queryKey: ["fees", unit] });
}
