import { m } from "@cendekia/i18n/messages";
import { ErrorState } from "@cendekia/ui/components/error-state";
import { Block } from "@cendekia/ui/components/page";
import { Skeleton, SkeletonGroup } from "@cendekia/ui/components/skeleton";
import type { UseQueryResult } from "@tanstack/react-query";

/** Moves focus to an element as it appears, for views that replace the one before. */
export const focus = (element: HTMLElement | null) => element?.focus();

type Props = { query: UseQueryResult; explain: (error: unknown) => string };

/** Stands in for a record in a sheet or dialog: its skeleton, or what went wrong with a retry. */
export function Waiting({ query, explain }: Props) {
  if (query.isError)
    return <ErrorState title={explain(query.error)} onRetry={() => void query.refetch()} />;
  return (
    <SkeletonGroup className="flex flex-col gap-3">
      <Skeleton className="h-10" />
      <Skeleton className="h-10" />
      <Skeleton className="h-10" />
    </SkeletonGroup>
  );
}

/** Stands in for a whole record page. */
export function RecordWaiting({ query, explain }: Props) {
  if (query.isError)
    return <ErrorState title={explain(query.error)} onRetry={() => void query.refetch()} />;
  return (
    <Block fill>
      <SkeletonGroup label={m.pupil_loading()} className="grid gap-3 @4xl:grid-cols-3">
        <Skeleton className="min-h-60 rounded-xl @4xl:col-span-2" />
        <Skeleton className="min-h-60 rounded-xl" />
      </SkeletonGroup>
    </Block>
  );
}
