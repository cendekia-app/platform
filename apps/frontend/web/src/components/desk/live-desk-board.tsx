import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { ErrorState } from "@cendekia/ui/components/error-state";
import { Skeleton, SkeletonGroup } from "@cendekia/ui/components/skeleton";
import { useMemo, type ComponentProps } from "react";

import { DeskBoard } from "./desk-board";
import { useDeskList } from "./use-desk";

/** One kind of desk request read from its port, page by page. */
export function LiveDeskBoard(props: Omit<ComponentProps<typeof DeskBoard>, "rows" | "more">) {
  const { rows, query } = useDeskList(props.unit, props.kind, props.port);
  const { fetchNextPage, isFetchingNextPage } = query;
  const more = useMemo(
    () => (
      <Button loading={isFetchingNextPage} onClick={() => void fetchNextPage()}>
        {m.withdrawal_more()}
      </Button>
    ),
    [fetchNextPage, isFetchingNextPage],
  );
  if (query.isPending) {
    return (
      <SkeletonGroup>
        <Skeleton className="h-14" />
        <Skeleton className="h-16" />
        <Skeleton className="h-16" />
        <Skeleton className="h-16" />
      </SkeletonGroup>
    );
  }
  // A failed refresh keeps the board mounted: it may hold an unresolved cancellation.
  if (query.isError && !query.data) return <ErrorState onRetry={() => void query.refetch()} />;
  return <DeskBoard {...props} rows={rows} more={query.hasNextPage ? more : null} />;
}
