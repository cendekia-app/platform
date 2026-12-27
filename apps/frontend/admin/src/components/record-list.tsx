import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardFooter, CardHeader } from "@cendekia/ui/components/card";
import { DataList, type DataColumn, type DataRow } from "@cendekia/ui/components/data-list";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { ListError, ListLoading } from "@cendekia/ui/components/list-state";
import type { ReactNode } from "react";

import { consoleError } from "~/lib/console-api";
import type { Pages } from "~/lib/use-pages";

type Empty = { title: string; description?: string; action?: ReactNode; icon?: ReactNode };

/** A list of records in one card: its tools on top, the rows, and the way to load older ones at the foot. */
export function RecordList<T>({
  title,
  actions,
  toolbar,
  pages,
  shown = pages.items,
  columns,
  row,
  empty,
}: {
  title?: string;
  actions?: ReactNode;
  toolbar?: ReactNode;
  pages: Pages<T>;
  /** The rows left after a filter on this device; all of them by default. */
  shown?: T[];
  columns: DataColumn[];
  row: (item: T) => DataRow;
  empty: Empty;
}) {
  return (
    <Card>
      {title && <CardHeader title={title} actions={actions} />}
      {toolbar}
      {pages.error ? (
        <ListError message={consoleError(pages.error)} onRetry={pages.retry} />
      ) : pages.loading ? (
        <ListLoading columns={columns.length} />
      ) : shown.length ? (
        <DataList columns={columns} rows={shown.map(row)} />
      ) : pages.items.length ? (
        <EmptyState title={m.console_no_match()} description={m.console_no_match_next()} />
      ) : (
        <EmptyState {...empty} />
      )}
      {pages.more && !pages.error && (
        <CardFooter className="justify-center">
          <Button loading={pages.loadingMore} onClick={pages.more}>
            {m.prepaid_more()}
          </Button>
        </CardFooter>
      )}
    </Card>
  );
}
