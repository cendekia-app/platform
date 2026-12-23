import { m } from "@cendekia/i18n/messages";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { ListError } from "@cendekia/ui/components/list-state";
import { Block } from "@cendekia/ui/components/page";
import { Skeleton } from "@cendekia/ui/components/skeleton";
import type { UseQueryResult } from "@tanstack/react-query";
import type { ReactNode } from "react";

const CARDS = ["a", "b", "c", "d"];

/** The overview's figures once they load; the cards' shapes while they load, a retry when they fail, and a plain
 * "not available" when the source has no figures yet. */
export function OverviewState<T>({
  query,
  children,
}: {
  query: UseQueryResult<T | null>;
  children: (data: T) => ReactNode;
}) {
  if (query.isPending)
    return (
      <Block className="grid grid-cols-2 gap-3 @5xl:grid-cols-4" aria-busy="true">
        {CARDS.map((k) => (
          <Skeleton key={k} className="h-44 rounded-xl" />
        ))}
      </Block>
    );
  if (query.isError)
    return (
      <Block className="rounded-xl bg-card shadow-card">
        <ListError onRetry={() => void query.refetch()} />
      </Block>
    );
  if (query.data === null)
    return (
      <Block className="rounded-xl bg-card shadow-card">
        <EmptyState
          title={m.dashboard_unavailable()}
          description={m.dashboard_unavailable_hint()}
        />
      </Block>
    );
  return children(query.data);
}
